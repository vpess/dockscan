package scan

import (
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/ui"
	"fmt"
	"os"
	"strings"
)

func RunZap(container docker.Container, prog ui.ProgressManager) error {
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("Failed to get current working directory: %w", err)
	}

	reportFile, err := report.NewReportFile("zap-report-" + container.Name)
	if err != nil {
		return err
	}

	prog.Start("Zap scan running at http://localhost:" + container.Port + "...\n")

	_, err = docker.Exec(
		"run", "--rm",
		"-v", fmt.Sprintf("%s:/zap/wrk/:rw", wd),
		"--network=host",
		"ghcr.io/zaproxy/zaproxy:stable",
		"zap-full-scan.py",
		"-t", fmt.Sprintf("http://localhost:%s", container.Port),
		"-r", reportFile,
	)
	if err != nil {
		if strings.Contains(err.Error(), "exit status 2") {
			// Exit code 2 is expected when vulnerabilities are found
		} else {
			return fmt.Errorf("\nFailed to run ZAP: %w", err)
		}
	}

	if _, err := os.Stat(reportFile); err != nil {
		return fmt.Errorf("Error: Zap report not found at %s", reportFile)
	}

	prog.Stop(fmt.Sprintf("Zap report created: %s\n", reportFile))

	return nil
}
