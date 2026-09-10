package ui

import (
	"fmt"
	"strings"

	"github.com/briandowns/spinner"
)

type ProgressManager interface {
	Start(msg string)
	Stop(finalMsg string)
	Fail(msg string)
}

type SpinnerProgress struct {
	instance *spinner.Spinner
	running  bool
}

func NewSpinnerProgress() *SpinnerProgress {
	return &SpinnerProgress{
		instance: NewSpinner(""),
	}
}

func (s *SpinnerProgress) Start(msg string) {
	s.instance.Suffix = " " + msg
	s.instance.Start()
	s.running = true
}

func (s *SpinnerProgress) Stop(finalMsg string) {
	if !s.running {
		return
	}
	s.instance.FinalMSG = finalMsg
	s.instance.Stop()
	s.running = false
}

func (s *SpinnerProgress) Fail(msg string) {
	if s.running {
		s.instance.FinalMSG = msg
		s.instance.Stop()
		s.running = false
		return
	}

	if !strings.HasSuffix(msg, "\n") {
		msg += "\n"
	}
	fmt.Fprint(s.instance.Writer, msg)
}

type QuietProgress struct{}

func (q *QuietProgress) Start(msg string) {}

func (q *QuietProgress) Stop(finalMsg string) {}

func (q *QuietProgress) Fail(msg string) {}
