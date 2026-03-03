package ui

import (
	"time"

	"github.com/briandowns/spinner"
	"github.com/mattn/go-colorable"
)

func NewSpinner(suffix string) *spinner.Spinner {
	s := spinner.New(spinner.CharSets[11], 80*time.Millisecond)

	s.Writer = colorable.NewColorableStdout()

	s.Color("yellow")
	s.Suffix = " " + suffix

	return s
}
