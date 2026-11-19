package scan

import (
	"fmt"
	"time"
)

const (
	ScanSonar = "SonarQube"
	ScanTrivy = "Trivy"
	ScanZap   = "ZAP"

	SonarPropertiesFile = "sonar-project.properties"
)

func ScanFailed(scan string, err error) error {
	return fmt.Errorf("%s scan failed: %w", scan, err)
}

func ScanFailedForImage(scan, image string, err error) error {
	return fmt.Errorf("%s scan failed for image '%s': %w", scan, image, err)
}

func ScanFailedForTarget(scan, target, port string, err error) error {
	return fmt.Errorf("%s scan failed for '%s' on port %s: %w", scan, target, port, err)
}

func ReportCreateFailed(scan string, err error) error {
	return fmt.Errorf("%s report creation failed: %w", scan, err)
}

func ReportWriteFailed(scan, path string, err error) error {
	return fmt.Errorf("%s report write failed for '%s': %w", scan, path, err)
}

func ReportMissing(scan, path, target string) error {
	return fmt.Errorf("%s report was not created at '%s': verify the target at %s is reachable",
		scan, path, target)
}

func MissingProperty(property, file string) error {
	return fmt.Errorf("%s not found in %s", property, file)
}

func ConfigFileMissing(file, path string) error {
	return fmt.Errorf("%s not found at %s", file, path)
}

func ConfigParseFailed(file string, err error) error {
	return fmt.Errorf("failed to parse %s: %w", file, err)
}

func SonarIssuesFetchFailed(err error) error {
	return fmt.Errorf("SonarQube issues report failed: %w", err)
}

func ScanTimedOut(scan string, timeout time.Duration) error {
	return fmt.Errorf("%s scan timed out after %s", scan, timeout)
}

func ContainerRequired(scan string) error {
	return fmt.Errorf("%s scan requires a running container", scan)
}

func ImageRequired(scan string) error {
	return fmt.Errorf("%s scan requires an image, a container, or a Dockerfile in the current directory", scan)
}

func ImageBuildFailed(err error) error {
	return fmt.Errorf("docker build failed: %w", err)
}
