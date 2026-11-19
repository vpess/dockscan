package tests

import (
	"dockscan/internal/docker"
	"dockscan/internal/scan"
	"errors"
	"fmt"
	"strings"
	"testing"
)

type zapFakeExit int

func (f zapFakeExit) Error() string { return fmt.Sprintf("exit status %d", int(f)) }
func (f zapFakeExit) ExitCode() int { return int(f) }

func TestInterpretZapExit(t *testing.T) {
	container := docker.Container{Name: "app", Port: "3000"}

	cases := []struct {
		name    string
		err     error
		wantErr bool
	}{
		{"no error", nil, false},
		{"FAIL alerts (exit 1)", fmt.Errorf("docker run failed: %w", zapFakeExit(1)), false},
		{"WARN alerts (exit 2)", fmt.Errorf("docker run failed: %w", zapFakeExit(2)), false},
		{"internal failure (exit 3)", fmt.Errorf("docker run failed: %w", zapFakeExit(3)), true},
		{"error without exit code", errors.New("docker not found"), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := scan.InterpretZapExit(container, tc.err)
			if (err != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v, got %v", tc.wantErr, err)
			}
			if err != nil && (!strings.Contains(err.Error(), "ZAP scan failed for 'app' on port 3000") ||
				strings.Contains(err.Error(), "Quality Gate")) {
				t.Fatalf("unexpected message: %v", err)
			}
		})
	}
}
