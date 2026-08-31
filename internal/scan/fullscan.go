package scan

import (
	"dockscan/internal/docker"
	"dockscan/internal/ui"
	"fmt"
	"os"
)

func RunFullScan(container docker.Container, prog ui.ProgressManager) error {
	if err := RunSonar(container, prog); err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  SonarQube scan failed (continuing): %v\n", err)
	}
	if err := RunTrivy(container, prog); err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  Trivy scan failed (continuing): %v\n", err)
	}
	if err := RunZap(container, prog); err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  ZAP scan failed (continuing): %v\n", err)
	}
	return nil
}
