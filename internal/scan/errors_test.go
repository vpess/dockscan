package scan

import (
	"errors"
	"testing"
)

func TestErrorHelpers(t *testing.T) {
	cause := errors.New("boom")

	cases := []struct {
		name  string
		err   error
		want  string
		wraps bool
	}{
		{"scanFailed", scanFailed(scanSonar, cause), "SonarQube scan failed: boom", true},
		{"scanFailedForImage", scanFailedForImage(scanTrivy, "nginx:latest", cause), "Trivy scan failed for image 'nginx:latest': boom", true},
		{"scanFailedForTarget", scanFailedForTarget(scanZap, "app", "9000", cause), "ZAP scan failed for 'app' on port 9000: boom", true},
		{"reportCreateFailed", reportCreateFailed(scanTrivy, cause), "Trivy report creation failed: boom", true},
		{"reportWriteFailed", reportWriteFailed(scanZap, "out.html", cause), "ZAP report write failed for 'out.html': boom", true},
		{"missingProperty", missingProperty("sonar.token", sonarPropertiesFile), "sonar.token not found in sonar-project.properties", false},
		{"configFileMissing", configFileMissing(sonarPropertiesFile, "/tmp/x"), "sonar-project.properties not found at /tmp/x", false},
		{"configParseFailed", configParseFailed(sonarPropertiesFile, cause), "failed to parse sonar-project.properties: boom", true},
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
	err := reportMissing(scanZap, "zap.html", "http://localhost:9000")

	want := "ZAP report was not created at 'zap.html': verify the target at http://localhost:9000 is reachable"
	if err.Error() != want {
		t.Fatalf("got %q, want %q", err.Error(), want)
	}
}
