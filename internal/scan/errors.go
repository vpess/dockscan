package scan

import "fmt"

const (
	scanSonar = "SonarQube"
	scanTrivy = "Trivy"
	scanZap   = "ZAP"

	sonarPropertiesFile = "sonar-project.properties"
)

func scanFailed(scan string, err error) error {
	return fmt.Errorf("%s scan failed: %w", scan, err)
}

func scanFailedForImage(scan, image string, err error) error {
	return fmt.Errorf("%s scan failed for image '%s': %w", scan, image, err)
}

func scanFailedForTarget(scan, target, port string, err error) error {
	return fmt.Errorf("%s scan failed for '%s' on port %s: %w", scan, target, port, err)
}

func reportCreateFailed(scan string, err error) error {
	return fmt.Errorf("%s report creation failed: %w", scan, err)
}

func reportWriteFailed(scan, path string, err error) error {
	return fmt.Errorf("%s report write failed for '%s': %w", scan, path, err)
}

func reportMissing(scan, path, target string) error {
	return fmt.Errorf("%s report was not created at '%s': verify the target at %s is reachable",
		scan, path, target)
}

func missingProperty(property, file string) error {
	return fmt.Errorf("%s not found in %s", property, file)
}

func configFileMissing(file, path string) error {
	return fmt.Errorf("%s not found at %s", file, path)
}

func configParseFailed(file string, err error) error {
	return fmt.Errorf("failed to parse %s: %w", file, err)
}
