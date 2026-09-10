package scan

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/ui"
	"fmt"
	"os"
	"strings"
)

func RunZap(ctx context.Context, container docker.Container, prog ui.ProgressManager) error {
	wd, err := os.Getwd()
	if err != nil {
		scanErr := scanFailed(scanZap, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	reportFile, err := report.NewReportFile("zap-report-" + container.Name)
	if err != nil {
		scanErr := reportCreateFailed(scanZap, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	prog.Start("Zap scan running at http://localhost:" + container.Port + "...")

	_, err = docker.ExecContext(ctx,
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
			scanErr := scanFailedForTarget(scanZap, container.Name, container.Port, err)
			prog.Fail(scanErr.Error())
			return scanErr
		}
	}

	if _, err := os.Stat(reportFile); err != nil {
		scanErr := reportMissing(scanZap, reportFile, "http://localhost:"+container.Port)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	prog.Stop(fmt.Sprintf("Zap report created: %s\n", reportFile))

	return nil
}
