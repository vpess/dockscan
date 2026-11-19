package sonarqube

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func ScannerArgs(containerName, sourceDir string, props map[string]string) []string {
	args := []string{
		"run", "--name", containerName,
		"-v", fmt.Sprintf("%s:/usr/src", sourceDir),
		"sonarsource/sonar-scanner-cli:latest",
	}

	keys := make([]string, 0, len(props))
	for k := range props {
		if k == "sonar.token" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		args = append(args, "-D"+k+"="+props[k])
	}
	return args
}

// RunFailed adds the scanner log location and its last lines to a failed run.
func RunFailed(logPath string, err error) error {
	return fmt.Errorf("%w (log: %s)%s", err, logPath, logTail(logPath, 5))
}

func logTail(path string, n int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	var lines []string
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	if len(lines) == 0 {
		return ""
	}
	return "\n" + strings.Join(lines, "\n")
}
