package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	tsMu   sync.Mutex
	lastTS string
	tsSeq  int
)

func uniqueTimestamp() string {
	tsMu.Lock()
	defer tsMu.Unlock()

	ts := time.Now().Format("20060102_150405.000000000")
	if ts == lastTS {
		tsSeq++
		return fmt.Sprintf("%s_%d", ts, tsSeq)
	}

	lastTS = ts
	tsSeq = 0
	return ts
}

func NewReportFile(prefix string) (string, error) {
	return NewReportFileExt(prefix, "html")
}

func NewReportFileExt(prefix, ext string) (string, error) {
	reportsDir := "dockscan-reports"

	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create reports directory: %w", err)
	}

	safePrefix := strings.ReplaceAll(prefix, "/", "-")
	name := fmt.Sprintf("%s_%s.%s", safePrefix, uniqueTimestamp(), ext)

	return filepath.Join(reportsDir, name), nil
}
