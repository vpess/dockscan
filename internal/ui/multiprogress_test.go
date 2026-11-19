package ui

import (
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMultiSpinnerConcurrent(t *testing.T) {
	ms := NewMultiSpinner([]string{"a", "b", "c"}, false)
	ms.isTTY = true
	ms.out = io.Discard

	ms.Start()

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			for j := 0; j < 200; j++ {
				ms.SetRunning(i, "running")
				ms.SetDone(i, "done", j%2 == 0)
			}
		}(i)
	}
	wg.Wait()

	ms.Stop()
}

func TestMultiSpinnerNonTTYFallback(t *testing.T) {
	var buf safeBuffer

	ms := NewMultiSpinner([]string{"a", "b"}, false)
	ms.isTTY = false
	ms.out = &buf

	ms.Start()
	ms.SetRunning(0, "a running...")
	ms.SetDone(0, "a done\n", true)
	ms.SetDone(1, "b failed", false)
	ms.Stop()

	out := buf.String()
	if out == "" {
		t.Fatal("expected serialized output in non-TTY mode")
	}
}

func TestIndexedProgressFailRendersCross(t *testing.T) {
	var buf safeBuffer

	ms := NewMultiSpinner([]string{"a"}, false)
	ms.isTTY = false
	ms.out = &buf

	ms.Start()

	p := NewIndexedProgress(ms, 0)
	p.Start("a running...")
	p.Fail("a failed")

	ms.Stop()

	out := buf.String()
	if !strings.Contains(out, "✖") {
		t.Fatalf("expected failure mark in output, got %q", out)
	}
	if strings.Contains(out, "✔") {
		t.Fatalf("did not expect success mark in output, got %q", out)
	}
}

func TestIndexedProgressFailKeepsLines(t *testing.T) {
	var buf safeBuffer

	ms := NewMultiSpinner([]string{"a"}, false)
	ms.isTTY = false
	ms.out = &buf

	ms.Start()

	p := NewIndexedProgress(ms, 0)
	p.Fail("first line\n  second line")

	ms.Stop()

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), buf.String())
	}
	if !strings.HasSuffix(lines[0], "first line") {
		t.Fatalf("unexpected first line %q", lines[0])
	}
	if !strings.HasSuffix(lines[1], "second line") || strings.HasPrefix(strings.TrimLeft(lines[1], " "), "[") {
		t.Fatalf("expected indented continuation without timestamp, got %q", lines[1])
	}
}

func TestTimestampIsTimeOnly(t *testing.T) {
	var buf safeBuffer

	ms := NewMultiSpinner([]string{"a"}, false)
	ms.isTTY = false
	ms.out = &buf
	ms.now = func() time.Time { return time.Date(2026, 10, 27, 15, 42, 21, 0, time.UTC) }

	ms.SetRunning(0, "a running...")
	ms.SetDone(0, "a done", true)

	out := buf.String()
	if !strings.Contains(out, " [15:42:21] a running...") || !strings.Contains(out, "✔ [15:42:21] a done") {
		t.Fatalf("expected hour-only timestamps, got %q", out)
	}
	if strings.Contains(out, "2026") {
		t.Fatalf("date must not be printed, got %q", out)
	}
}

func TestRedrawRewindsWrappedRows(t *testing.T) {
	var buf safeBuffer

	ms := NewMultiSpinner([]string{"a", "b"}, false)
	ms.isTTY = true
	ms.out = &buf
	ms.now = func() time.Time { return time.Date(2026, 10, 27, 15, 42, 21, 0, time.UTC) }
	ms.width = func() int { return 20 }

	// " X [15:42:21] " is 14 columns; "a running..." is 12 columns: 26 columns = 2 rows at width 20.
	ms.SetRunning(0, "a running...")
	ms.SetRunning(1, "b running...")

	// Redraw with a 64-column entry (4 rows) and the other entry at 2 rows: 6 rows total.
	buf.Reset()
	ms.SetDone(0, strings.Repeat("x", 50), true)
	if !strings.HasPrefix(buf.String(), "\033[4A") {
		t.Fatalf("expected rewind of 4 rows, got %q", buf.String())
	}

	buf.Reset()
	ms.SetRunning(1, "b running...")
	if !strings.HasPrefix(buf.String(), "\033[6A") {
		t.Fatalf("expected rewind of 6 rows, got %q", buf.String())
	}
}

type safeBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *safeBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = nil
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}
