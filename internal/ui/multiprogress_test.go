package ui

import (
	"io"
	"strings"
	"sync"
	"testing"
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

func TestIndexedProgressFailCollapsesMultiline(t *testing.T) {
	var buf safeBuffer

	ms := NewMultiSpinner([]string{"a"}, false)
	ms.isTTY = false
	ms.out = &buf

	ms.Start()

	p := NewIndexedProgress(ms, 0)
	p.Fail("first line\n  second line")

	ms.Stop()

	out := buf.String()
	if !strings.Contains(out, "first line") || !strings.Contains(out, "second line") {
		t.Fatalf("expected collapsed message in output, got %q", out)
	}
	if strings.Contains(out, "first line\n") {
		t.Fatalf("expected newline to be collapsed, got %q", out)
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

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}
