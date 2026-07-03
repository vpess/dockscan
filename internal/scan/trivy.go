package scan

import (
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/ui"
	"fmt"
	"os"
)

func RunTrivy(container docker.Container, prog ui.ProgressManager) error {
	prog.Start("Trivy scan running...")

	output, err := docker.Exec(
		"run", "--rm",
		"-v", "/var/run/docker.sock:/var/run/docker.sock",
		"aquasec/trivy:latest",
		"image", container.Image,
		"--ignore-unfixed",
		"--format", "template",
		"--template", "@/contrib/html.tpl",
	)
	if err != nil {
		return fmt.Errorf("Trivy scan failed for image '%s': %w", container.Image, err)
	}

	reportFile, err := report.NewReportFile("trivy-report-" + container.Name)
	if err != nil {
		return fmt.Errorf("failed to create Trivy report file: %w", err)
	}

	err = os.WriteFile(reportFile, output, 0644)
	if err != nil {
		return fmt.Errorf("failed to write Trivy report to '%s': %w", reportFile, err)
	}

	prog.Stop(fmt.Sprintf("Trivy report created: %s\n", reportFile))

	return nil
}
