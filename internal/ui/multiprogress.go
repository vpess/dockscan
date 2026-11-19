package ui

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/mattn/go-colorable"
	"golang.org/x/term"
)

const (
	stateRunning = iota
	stateDone
	stateFailed
)

const (
	timeLayout       = "15:04:05"
	defaultTermWidth = 80
)

var (
	yellow = color.New(color.FgYellow).SprintFunc()
	green  = color.New(color.FgGreen).SprintFunc()
	red    = color.New(color.FgRed).SprintFunc()

	ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
)

type line struct {
	label      string
	msg        string
	state      int
	spinnerIdx int
	ts         time.Time
}

type MultiSpinner struct {
	mu       sync.Mutex
	lines    []line
	out      io.Writer
	ticker   *time.Ticker
	done     chan struct{}
	stopOnce sync.Once
	rendered bool
	rows     int // terminal rows used by the last render, wrapped lines included
	stopped  bool
	isTTY    bool
	quiet    bool
	now      func() time.Time
	width    func() int
}

type IndexedProgress struct {
	ms  *MultiSpinner
	idx int
}

func NewMultiSpinner(labels []string, quiet bool) *MultiSpinner {
	now := time.Now
	lines := make([]line, len(labels))
	for i, label := range labels {
		lines[i] = line{
			label: label,
			msg:   label + " running...",
			state: stateRunning,
			ts:    now(),
		}
	}

	return &MultiSpinner{
		lines:  lines,
		out:    colorable.NewColorableStdout(),
		ticker: time.NewTicker(80 * time.Millisecond),
		done:   make(chan struct{}),
		isTTY:  term.IsTerminal(int(os.Stdout.Fd())),
		quiet:  quiet,
		now:    now,
		width:  currentTermWidth,
	}
}

func NewIndexedProgress(m *MultiSpinner, idx int) *IndexedProgress {
	return &IndexedProgress{ms: m, idx: idx}
}

func (p *IndexedProgress) Start(msg string) {
	p.ms.SetRunning(p.idx, msg)
}

func (p *IndexedProgress) Stop(finalMsg string) {
	p.ms.setDone(p.idx, finalMsg, true)
}

func (p *IndexedProgress) Fail(msg string) {
	p.ms.setDone(p.idx, msg, false)
}

func (m *MultiSpinner) Start() {
	if !m.isTTY || m.quiet {
		return
	}

	fmt.Fprint(m.out, "\033[?25l")
	m.mu.Lock()
	m.renderLocked()
	m.mu.Unlock()

	go func() {
		for {
			select {
			case <-m.done:
				return
			case <-m.ticker.C:
				m.tick()
			}
		}
	}()
}

func (m *MultiSpinner) SetRunning(idx int, msg string) {
	if idx < 0 || idx >= len(m.lines) {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.lines[idx].msg = normalizeMessage(msg)
	m.lines[idx].state = stateRunning
	m.lines[idx].ts = m.now()

	if !m.isTTY || m.quiet {
		if !m.quiet {
			m.printEntry("", m.lines[idx].ts, m.lines[idx].msg)
		}
		return
	}
	m.renderLocked()
}

func (m *MultiSpinner) SetDone(idx int, finalMsg string, success bool) {
	m.setDone(idx, finalMsg, success)
}

func (m *MultiSpinner) setDone(idx int, finalMsg string, success bool) {
	if idx < 0 || idx >= len(m.lines) {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.lines[idx].msg = normalizeMessage(finalMsg)
	m.lines[idx].ts = m.now()
	if success {
		m.lines[idx].state = stateDone
	} else {
		m.lines[idx].state = stateFailed
	}

	if !m.isTTY || m.quiet {
		if !m.quiet {
			m.printEntry(m.stateMark(m.lines[idx].state), m.lines[idx].ts, m.lines[idx].msg)
		}
		return
	}
	m.renderLocked()
}

func (m *MultiSpinner) Stop() {
	m.stopOnce.Do(func() {
		if !m.isTTY || m.quiet {
			return
		}

		close(m.done)
		m.ticker.Stop()

		m.mu.Lock()
		m.stopped = true
		m.renderLocked()
		m.mu.Unlock()
		fmt.Fprint(m.out, "\033[?25h")
	})
}

func (m *MultiSpinner) tick() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped {
		return
	}

	for i := range m.lines {
		if m.lines[i].state == stateRunning {
			m.lines[i].spinnerIdx = (m.lines[i].spinnerIdx + 1) % len(spinner.CharSets[11])
		}
	}
	m.renderLocked()
}

// renderLocked redraws the block in place. It rewinds by the physical rows of the
// previous draw, so wrapped lines are erased too. The whole frame is built in memory
// and written with a single call, so the terminal never shows a half-drawn block.
func (m *MultiSpinner) renderLocked() {
	var frame strings.Builder
	if m.rendered {
		fmt.Fprintf(&frame, "\033[%dA", m.rows)
	}
	frame.WriteString("\033[J")

	width := m.width()
	m.rows = 0
	for i := range m.lines {
		l := &m.lines[i]
		mark := m.stateMark(l.state)
		if l.state == stateRunning {
			mark = yellow(string(spinner.CharSets[11][l.spinnerIdx]))
		}
		for _, text := range formatEntry(mark, l.ts, l.msg) {
			frame.WriteString("\r\033[K" + text + "\n")
			m.rows += physicalRows(visibleWidth(text), width)
		}
	}

	io.WriteString(m.out, frame.String())
	m.rendered = true
}

// printEntry writes one entry line by line for non-interactive output.
func (m *MultiSpinner) printEntry(mark string, ts time.Time, msg string) {
	for _, text := range formatEntry(mark, ts, msg) {
		fmt.Fprintln(m.out, text)
	}
}

// formatEntry lays out one progress entry as mark, time and message. Continuation
// lines are indented to the message column and do not repeat the time.
func formatEntry(mark string, ts time.Time, msg string) []string {
	head := " "
	if mark != "" {
		head += mark + " "
	}
	head += "[" + ts.Format(timeLayout) + "] "
	pad := strings.Repeat(" ", visibleWidth(head))

	parts := strings.Split(msg, "\n")
	out := make([]string, len(parts))
	for i, part := range parts {
		prefix := pad
		if i == 0 {
			prefix = head
		}
		out[i] = prefix + strings.TrimRight(part, "\r")
	}
	return out
}

// normalizeMessage keeps line breaks of multi-line messages; only trailing newlines are dropped.
func normalizeMessage(msg string) string {
	return strings.TrimRight(msg, "\r\n")
}

func visibleWidth(s string) int {
	return utf8.RuneCountInString(ansiPattern.ReplaceAllString(s, ""))
}

func physicalRows(lineWidth, termWidth int) int {
	if termWidth <= 0 {
		termWidth = defaultTermWidth
	}
	if lineWidth <= 0 {
		return 1
	}
	return (lineWidth + termWidth - 1) / termWidth
}

func currentTermWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return defaultTermWidth
	}
	return width
}

func (m *MultiSpinner) stateMark(state int) string {
	if state == stateFailed {
		return red("✖")
	}
	return green("✔")
}
