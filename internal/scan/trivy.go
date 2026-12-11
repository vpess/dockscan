package scan

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/scan/sonarqube"
	"dockscan/internal/ui"
	"fmt"
	"os"
	"time"
)

const imageBuildTimeout = 15 * time.Minute

func RunTrivy(ctx context.Context, container docker.Container, prog ui.ProgressManager) error {
	image := container.Image
	if image == "" {
		if container.Dockerfile == "" {
			err := ImageRequired(ScanTrivy)
			prog.Fail(err.Error())
			return err
		}

		prog.Start("Building image from Dockerfile...")
		tag, err := buildDirectoryImage(ctx, container)
		if err != nil {
			prog.Fail(err.Error())
			return err
		}
		// The temporary image is removed even when the scan fails or is canceled.
		defer func() { _ = docker.RemoveImage(tag) }()
		image = tag
	}

	prog.Start("Trivy scan running...")

	output, err := docker.ExecContext(ctx,
		"run", "--rm",
		"-v", "/var/run/docker.sock:/var/run/docker.sock",
		"aquasec/trivy:latest",
		"image", image,
		"--ignore-unfixed",
		"--format", "template",
		"--template", "@/contrib/html.tpl",
	)
	if err != nil {
		scanErr := ScanFailedForImage(ScanTrivy, image, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	reportFile, err := report.NewReportFile("trivy-report-" + container.Name)
	if err != nil {
		scanErr := ReportCreateFailed(ScanTrivy, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	err = os.WriteFile(reportFile, output, 0644)
	if err != nil {
		scanErr := ReportWriteFailed(ScanTrivy, reportFile, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	prog.Stop(fmt.Sprintf("Trivy report created: %s\n", reportFile))

	return nil
}

func buildDirectoryImage(ctx context.Context, container docker.Container) (string, error) {
	logPath, err := report.NewReportFileExt(".docker-build-"+container.Name, "log")
	if err != nil {
		return "", ReportCreateFailed(ScanTrivy, err)
	}

	buildCtx, cancel := context.WithTimeout(ctx, imageBuildTimeout)
	defer cancel()

	tag, err := docker.BuildImage(buildCtx, container.SourceDir, container.Name, logPath)
	if err != nil {
		if timedOut(buildCtx) {
			return "", ScanTimedOut(ScanTrivy, imageBuildTimeout)
		}
		return "", ScanFailed(ScanTrivy, ImageBuildFailed(sonarqube.RunFailed(logPath, err)))
	}
	return tag, nil
}
