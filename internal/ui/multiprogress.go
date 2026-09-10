package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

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

var (
	yellow = color.New(color.FgYellow).SprintFunc()
	green  = color.New(color.FgGreen).SprintFunc()
	red    = color.New(color.FgRed).SprintFunc()
)

type line struct {
	label      string
	msg        string
	state      int
	spinnerIdx int
}

type MultiSpinner struct {
	mu       sync.Mutex
	lines    []line
	out      io.Writer
	ticker   *time.Ticker
	done     chan struct{}
	stopOnce sync.Once
	rendered bool
	stopped  bool
	isTTY    bool
	quiet    bool
}

type IndexedProgress struct {
	ms  *MultiSpinner
	idx int
}

func NewMultiSpinner(labels []string, quiet bool) *MultiSpinner {
	lines := make([]line, len(labels))
	for i, label := range labels {
		lines[i] = line{
			label: label,
			msg:   label + " running...",
			state: stateRunning,
		}
	}

	return &MultiSpinner{
		lines:  lines,
		out:    colorable.NewColorableStdout(),
		ticker: time.NewTicker(80 * time.Millisecond),
		done:   make(chan struct{}),
		isTTY:  term.IsTerminal(int(os.Stdout.Fd())),
		quiet:  quiet,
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

	m.lines[idx].msg = msg
	m.lines[idx].state = stateRunning

	if !m.isTTY || m.quiet {
		if !m.quiet {
			fmt.Fprintf(m.out, " %s\n", msg)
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

	m.lines[idx].msg = sanitizeLine(finalMsg)
	if success {
		m.lines[idx].state = stateDone
	} else {
		m.lines[idx].state = stateFailed
	}

	if !m.isTTY || m.quiet {
		if !m.quiet {
			fmt.Fprintf(m.out, " %s %s\n", m.stateMark(m.lines[idx].state), m.lines[idx].msg)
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

func (m *MultiSpinner) renderLocked() {
	if m.rendered {
		fmt.Fprintf(m.out, "\033[%dA", len(m.lines))
	}

	for i := range m.lines {
		l := &m.lines[i]
		fmt.Fprint(m.out, "\r\033[K ")
		if l.state == stateRunning {
			fmt.Fprintf(m.out, "%s %s\n", yellow(string(spinner.CharSets[11][l.spinnerIdx])), l.msg)
		} else {
			fmt.Fprintf(m.out, "%s %s\n", m.stateMark(l.state), l.msg)
		}
	}

	m.rendered = true
}

func sanitizeLine(msg string) string {
	replacer := strings.NewReplacer("\n", " ", "\r", " ")
	return strings.TrimSpace(replacer.Replace(msg))
}

func (m *MultiSpinner) stateMark(state int) string {
	if state == stateFailed {
		return red("✖")
	}
	return green("✔")
}
