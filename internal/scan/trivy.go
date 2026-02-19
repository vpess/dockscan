package scan

import (
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/ui"
	"fmt"
	"os"
)

func RunTrivy(container docker.Container, prog ui.ProgressManager) error {
	prog.Start("Trivy scan running...\n")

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
		return fmt.Errorf("\nFailed to run Trivy: %w", err)
	}

	reportFile, err := report.NewReportFile("trivy-report-" + container.Name)
	if err != nil {
		return err
	}

	err = os.WriteFile(reportFile, output, 0644)
	if err != nil {
		return fmt.Errorf("\nFailed to save Trivy report: %w", err)
	}

	prog.Stop(fmt.Sprintf("Trivy report created: %s\n", reportFile))

	return nil
}
