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
		return fmt.Errorf("ZAP scan: failed to get working directory: %w", err)
	}

	reportFile, err := report.NewReportFile("zap-report-" + container.Name)
	if err != nil {
		return fmt.Errorf("failed to create ZAP report file: %w", err)
	}

	prog.Start("Zap scan running at http://localhost:" + container.Port + "...")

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
			// Exit code 2: vulnerabilities found — expected from ZAP, not an error
		} else {
			return fmt.Errorf("ZAP scan failed for '%s' on port %s: %w",
				container.Name, container.Port, err)
		}
	}

	if _, err := os.Stat(reportFile); err != nil {
		return fmt.Errorf("ZAP report expected at '%s' was not created.\n"+
			"  Verify the target at http://localhost:%s is reachable.",
			reportFile, container.Port)
	}

	prog.Stop(fmt.Sprintf("Zap report created: %s\n", reportFile))

	return nil
}
