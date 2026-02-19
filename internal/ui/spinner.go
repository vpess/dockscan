package ui

import (
	"time"

	"github.com/briandowns/spinner"
)

func NewSpinner(suffix string) *spinner.Spinner {
	dots2 := []string{
		"⠋", "⠙", "⠹", "⠸", "⠼",
		"⠴", "⠦", "⠧", "⠇", "⠏",
	}

	s := spinner.New(dots2, 80*time.Millisecond)

	s.Color("yellow")
	s.Suffix = " " + suffix

	return s
}
