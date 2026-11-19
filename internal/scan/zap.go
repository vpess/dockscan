package scan

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/ui"
	"fmt"
	"os"
)

func RunZap(ctx context.Context, container docker.Container, prog ui.ProgressManager) error {
	if container.Standalone() {
		err := ContainerRequired(ScanZap)
		prog.Fail(err.Error())
		return err
	}

	wd, err := os.Getwd()
	if err != nil {
		scanErr := ScanFailed(ScanZap, err)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	reportFile, err := report.NewReportFile("zap-report-" + container.Name)
	if err != nil {
		scanErr := ReportCreateFailed(ScanZap, err)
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
	if err := InterpretZapExit(container, err); err != nil {
		prog.Fail(err.Error())
		return err
	}

	if _, err := os.Stat(reportFile); err != nil {
		scanErr := ReportMissing(ScanZap, reportFile, "http://localhost:"+container.Port)
		prog.Fail(scanErr.Error())
		return scanErr
	}

	prog.Stop(fmt.Sprintf("Zap report created: %s\n", reportFile))

	return nil
}

// InterpretZapExit maps the zap-full-scan exit code to a result. 1 (FAIL) and 2
// (WARN) mean alerts were found and the report exists, so they are not errors.
// Any other code is a ZAP execution failure.
func InterpretZapExit(container docker.Container, err error) error {
	if err == nil {
		return nil
	}
	if code, ok := docker.ExitCode(err); ok && (code == 1 || code == 2) {
		return nil
	}
	return ScanFailedForTarget(ScanZap, container.Name, container.Port, err)
}
