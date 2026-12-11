package scan

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/report"
	"dockscan/internal/scan/sonarqube"
	"dockscan/internal/ui"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const sonarScanTimeout = 10 * time.Minute

type sonarConfig struct {
	sourceDir    string
	props        map[string]string
	hostURL      string
	token        string
	projectKey   string
	dashboardURL string
}

func RunSonar(ctx context.Context, container docker.Container, prog ui.ProgressManager) error {
	cfg, err := loadSonarConfig(container)
	if err != nil {
		return failSonar(prog, err)
	}

	prog.Start("SonarQube scan running...")

	// One deadline covers the scanner run and the wait for the server.
	scanCtx, cancel := context.WithTimeout(ctx, sonarScanTimeout)
	defer cancel()

	logPath, err := runSonarScanner(scanCtx, container, cfg)
	if err != nil {
		return failSonar(prog, err)
	}

	task, err := waitForSonarProcessing(scanCtx, cfg, logPath, prog)
	if err != nil {
		return failSonar(prog, err)
	}

	qgFailed, err := sonarQualityGateFailed(ctx, cfg, task.AnalysisID)
	if err != nil {
		return failSonar(prog, err)
	}

	prog.Stop(sonarSummary(ctx, cfg, container.Name, qgFailed))
	return nil
}

func failSonar(prog ui.ProgressManager, err error) error {
	prog.Fail(err.Error())
	return err
}

// loadSonarConfig reads sonar-project.properties from the project and checks the required keys.
func loadSonarConfig(container docker.Container) (sonarConfig, error) {
	sourceDir, err := docker.GetContainerSourceDir(container)
	if err != nil {
		return sonarConfig{}, ScanFailed(ScanSonar, err)
	}

	propertiesPath := filepath.Join(sourceDir, SonarPropertiesFile)
	if _, err := os.Stat(propertiesPath); os.IsNotExist(err) {
		return sonarConfig{}, ConfigFileMissing(SonarPropertiesFile, propertiesPath)
	}

	props, err := sonarqube.ParseProperties(propertiesPath)
	if err != nil {
		return sonarConfig{}, ConfigParseFailed(SonarPropertiesFile, err)
	}

	cfg := sonarConfig{sourceDir: sourceDir, props: props}
	if cfg.hostURL, err = requiredSonarProperty(props, "sonar.host.url"); err != nil {
		return sonarConfig{}, err
	}
	if cfg.token, err = requiredSonarProperty(props, "sonar.token"); err != nil {
		return sonarConfig{}, err
	}
	if cfg.projectKey, err = requiredSonarProperty(props, "sonar.projectKey"); err != nil {
		return sonarConfig{}, err
	}
	cfg.dashboardURL = fmt.Sprintf("%v/dashboard?id=%s", cfg.hostURL, cfg.projectKey)
	return cfg, nil
}

func requiredSonarProperty(props map[string]string, key string) (string, error) {
	value, ok := props[key]
	if !ok || value == "" {
		return "", MissingProperty(key, SonarPropertiesFile)
	}
	return value, nil
}

// runSonarScanner runs the scanner container and returns the path of its log file.
func runSonarScanner(ctx context.Context, container docker.Container, cfg sonarConfig) (string, error) {
	logPath, err := report.NewReportFileExt(".sonar-scanner-"+container.Name, "log")
	if err != nil {
		return "", ReportCreateFailed(ScanSonar, err)
	}

	containerName := fmt.Sprintf("dockscan-sonar-%s-%d", container.Name, time.Now().UnixNano())
	defer func() {
		// Removes the scanner container even when the client was killed by a timeout or Ctrl+C.
		_, _ = docker.Exec("rm", "-f", containerName)
	}()

	// The scanner does not wait for the quality gate: dockscan waits for the server
	// to finish the analysis, so the result is read only after it is complete.
	cfg.props["sonar.qualitygate.wait"] = "false"
	// Keeps the scanner's .scannerwork inside the container, so nothing is written to the project.
	cfg.props["sonar.working.directory"] = "/tmp/.scannerwork"
	// Limits each HTTP request of the scanner (e.g. the report upload), not the whole scan.
	cfg.props["sonar.ws.timeout"] = "120"

	runErr := docker.ExecToFile(ctx, logPath, sonarqube.ScannerArgs(containerName, cfg.sourceDir, cfg.props)...)
	if timedOut(ctx) {
		return "", ScanTimedOut(ScanSonar, sonarScanTimeout)
	}
	if runErr != nil {
		return "", ScanFailed(ScanSonar, sonarqube.RunFailed(logPath, runErr))
	}
	return logPath, nil
}

// waitForSonarProcessing waits until the server finishes processing the report uploaded by the scanner.
func waitForSonarProcessing(ctx context.Context, cfg sonarConfig, logPath string, prog ui.ProgressManager) (sonarqube.ProcessingTask, error) {
	taskID, err := sonarqube.ReadProcessingTaskID(logPath)
	if err != nil {
		return sonarqube.ProcessingTask{}, ScanFailed(ScanSonar, err)
	}

	task, err := sonarqube.WaitForProcessingTask(ctx, cfg.hostURL, cfg.token, taskID, func(status string) {
		prog.Start("SonarQube analysis processing on server (" + status + ")...")
	})
	if timedOut(ctx) {
		return sonarqube.ProcessingTask{}, ScanTimedOut(ScanSonar, sonarScanTimeout)
	}
	if err != nil {
		return sonarqube.ProcessingTask{}, ScanFailed(ScanSonar, err)
	}
	return task, nil
}

func sonarQualityGateFailed(ctx context.Context, cfg sonarConfig, analysisID string) (bool, error) {
	qgStatus, err := sonarqube.FetchQualityGateStatus(ctx, cfg.hostURL, cfg.token, analysisID)
	if err != nil {
		return false, ScanFailed(ScanSonar, fmt.Errorf("quality gate query failed: %w", err))
	}

	qgFailed, err := sonarqube.QualityGateFailed(qgStatus)
	if err != nil {
		return false, ScanFailed(ScanSonar, err)
	}
	return qgFailed, nil
}

// sonarSummary builds the final message. A failure to fetch issues does not fail the scan.
func sonarSummary(ctx context.Context, cfg sonarConfig, containerName string, qgFailed bool) string {
	status := "SonarQube scan completed."
	if qgFailed {
		status = "SonarQube scan completed (Quality Gate FAILED)."
	}
	lines := []string{status, "Dashboard: " + cfg.dashboardURL}

	issuesFile, fetchErr := sonarqube.FetchIssues(ctx, cfg.hostURL, cfg.token, cfg.projectKey, containerName)
	if fetchErr != nil {
		lines = append(lines, "⚠️  "+SonarIssuesFetchFailed(fetchErr).Error())
	} else {
		lines = append(lines, "Report: "+issuesFile)
	}
	return strings.Join(lines, "\n")
}

func timedOut(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded)
}
