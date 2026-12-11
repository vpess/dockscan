package tests

import (
	"dockscan/internal/scan"
	"errors"
	"testing"
	"time"
)

func TestErrorHelpers(t *testing.T) {
	cause := errors.New("boom")

	cases := []struct {
		name  string
		err   error
		want  string
		wraps bool
	}{
		{"scanFailed", scan.ScanFailed(scan.ScanSonar, cause), "SonarQube scan failed: boom", true},
		{"scanFailedForImage", scan.ScanFailedForImage(scan.ScanTrivy, "nginx:latest", cause), "Trivy scan failed for image 'nginx:latest': boom", true},
		{"scanFailedForTarget", scan.ScanFailedForTarget(scan.ScanZap, "app", "9000", cause), "ZAP scan failed for 'app' on port 9000: boom", true},
		{"reportCreateFailed", scan.ReportCreateFailed(scan.ScanTrivy, cause), "Trivy report creation failed: boom", true},
		{"reportWriteFailed", scan.ReportWriteFailed(scan.ScanZap, "out.html", cause), "ZAP report write failed for 'out.html': boom", true},
		{"missingProperty", scan.MissingProperty("sonar.token", scan.SonarPropertiesFile), "sonar.token not found in sonar-project.properties", false},
		{"configFileMissing", scan.ConfigFileMissing(scan.SonarPropertiesFile, "/tmp/x"), "sonar-project.properties not found at /tmp/x", false},
		{"configParseFailed", scan.ConfigParseFailed(scan.SonarPropertiesFile, cause), "failed to parse sonar-project.properties: boom", true},
		{"scanTimedOut", scan.ScanTimedOut(scan.ScanSonar, 10*time.Minute), "SonarQube scan timed out after 10m0s", false},
	}

	for _, tc := range cases {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
		if tc.wraps && !errors.Is(tc.err, cause) {
			t.Errorf("%s: expected wrapped cause to be discoverable", tc.name)
		}
	}
}

func TestReportMissingMessage(t *testing.T) {
	err := scan.ReportMissing(scan.ScanZap, "zap.html", "http://localhost:9000")

	want := "ZAP report was not created at 'zap.html': verify the target at http://localhost:9000 is reachable"
	if err.Error() != want {
		t.Fatalf("got %q, want %q", err.Error(), want)
	}
}
