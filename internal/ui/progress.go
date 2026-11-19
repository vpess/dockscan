package ui

type ProgressManager interface {
	Start(msg string)
	Stop(finalMsg string)
	Fail(msg string)
}
