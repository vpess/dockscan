package ui

import "github.com/briandowns/spinner"

type ProgressManager interface {
	Start(msg string)
	Stop(finalMsg string)
}

type SpinnerProgress struct {
	instance *spinner.Spinner
}

func NewSpinnerProgress() *SpinnerProgress {
	return &SpinnerProgress{
		instance: NewSpinner(""),
	}
}

func (s *SpinnerProgress) Start(msg string) {
	s.instance.Suffix = " " + msg
	s.instance.Start()
}

func (s *SpinnerProgress) Stop(finalMsg string) {
	s.instance.FinalMSG = finalMsg
	s.instance.Stop()
}

type QuietProgress struct{}

func (q *QuietProgress) Start(msg string) {}

func (q *QuietProgress) Stop(finalMsg string) {}
