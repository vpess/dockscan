package scan

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/ui"
	"fmt"
	"os"
)

func RunTrivy(ctx context.Context, container docker.Container, prog ui.ProgressManager) error {
	prog.Start("Trivy scan running...")

	output, err := docker.ExecContext(ctx,
		"run", "--rm",
		"-v", "/var/run/docker.sock:/var/run/docker.sock",
		"aquasec/trivy:latest",
		"image", container.Image,
		"--ignore-unfixed",
		"--format", "template",
		"--template", "@/contrib/html.tpl",
	)
	if err != nil {
		scanErr := scanFailedForImage(scanTrivy, container.Image, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	reportFile, err := report.NewReportFile("trivy-report-" + container.Name)
	if err != nil {
		scanErr := reportCreateFailed(scanTrivy, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	err = os.WriteFile(reportFile, output, 0644)
	if err != nil {
		scanErr := reportWriteFailed(scanTrivy, reportFile, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	prog.Stop(fmt.Sprintf("Trivy report created: %s\n", reportFile))

	return nil
}
