package scan

import (
	"dockscan/internal/docker"
	"dockscan/internal/ui"
)

func RunFullScan(container docker.Container, prog ui.ProgressManager) error {
	RunTrivy(container, prog)

	RunZap(container, prog)

	return nil
}
