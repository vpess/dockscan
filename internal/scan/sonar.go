package scan

import (
	"bufio"
	"dockscan/internal/docker"
	"dockscan/internal/ui"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func parseSonarProperties(filePath string) (map[string]string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	props := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key != "" {
			props[key] = value
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return props, nil
}

func RunSonar(container docker.Container, prog ui.ProgressManager) error {
	sourceDir, err := docker.GetContainerSourceDir(container)
	if err != nil {
		return fmt.Errorf("SonarQube: %w", err)
	}

	propertiesPath := filepath.Join(sourceDir, "sonar-project.properties")
	if _, err := os.Stat(propertiesPath); os.IsNotExist(err) {
		return fmt.Errorf("sonar-project.properties not found at %s", propertiesPath)
	}

	props, err := parseSonarProperties(propertiesPath)
	if err != nil {
		return fmt.Errorf("failed to parse sonar-project.properties: %w", err)
	}

	sonarHostURL, ok := props["sonar.host.url"]
	if !ok || sonarHostURL == "" {
		return fmt.Errorf("sonar.host.url not found in sonar-project.properties")
	}

	sonarToken, ok := props["sonar.token"]
	if !ok || sonarToken == "" {
		return fmt.Errorf("sonar.token not found in sonar-project.properties")
	}

	projectKey, ok := props["sonar.projectKey"]
	if !ok || projectKey == "" {
		return fmt.Errorf("sonar.projectKey not found in sonar-project.properties")
	}

	dashboardURL := fmt.Sprintf("%v/dashboard?id=%s", sonarHostURL, projectKey)

	prog.Start("SonarQube scan running...")

	var sonarArgs []string
	for k, v := range props {
		sonarArgs = append(sonarArgs, "-D"+k+"="+v)
	}

	args := []string{
		"run", "--rm",
		"-e", fmt.Sprintf("SONAR_HOST_URL=%s", sonarHostURL),
		"-e", fmt.Sprintf("SONAR_TOKEN=%s", sonarToken),
		"-v", fmt.Sprintf("%s:/usr/src", sourceDir),
		"sonarsource/sonar-scanner-cli:latest",
	}
	args = append(args, sonarArgs...)

	_, err = docker.Exec(args...)

	if err != nil {
		var qg *docker.QualityGateError
		if errors.As(err, &qg) {
			prog.Stop(fmt.Sprintf(
				"SonarQube scan completed (Quality Gate FAILED). Check dashboard for more information: %s\n",
				dashboardURL,
			))
			return nil
		}
		return fmt.Errorf("SonarQube scan failed: %w", err)
	}

	prog.Stop(fmt.Sprintf(
		"SonarQube scan completed. Dashboard: %s\n",
		dashboardURL,
	))
	return nil
}
