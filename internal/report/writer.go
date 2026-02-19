package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func NewReportFile(prefix string) (string, error) {
	reportsDir := "dockscan-reports"

	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return "", fmt.Errorf("Error creating reports directory: %w", err)
	}

	ts := time.Now().Format("20060102_150405")
	safePrefix := strings.ReplaceAll(prefix, "/", "-")
	name := fmt.Sprintf("%s_%s.html", safePrefix, ts)

	return filepath.Join(reportsDir, name), nil
}
