package cmd

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/scan"
	"dockscan/internal/ui"
	"fmt"
	"os"
	"strings"
)

type Action struct {
	Label   string
	IsQuiet bool
	Run     func(ctx context.Context, container docker.Container, prog ui.ProgressManager) error
}

func selectScans() ([]Action, bool) {
	actions := []Action{
		{Label: "🔬 Full scan", IsQuiet: false, Run: scan.RunFullScan},
		{Label: "📊 SonarQube scan", IsQuiet: false, Run: scan.RunSonar},
		{Label: "🕋 Trivy scan", IsQuiet: false, Run: scan.RunTrivy},
		{Label: "⚡ Zap scan", IsQuiet: false, Run: scan.RunZap},
	}

	if scanFlag != "" {
		if queue := scansFromFlag(actions); len(queue) > 0 {
			return queue, false
		}
		fmt.Fprintln(os.Stderr, "   Showing interactive menu.")
	}

	return interactiveScans(actions), true
}

func expandFullScanIfNeeded(actions []Action, wantParallel bool) []Action {
	if !wantParallel || len(actions) != 1 || actions[0].Label != "🔬 Full scan" {
		return actions
	}

	return []Action{
		{Label: "📊 SonarQube scan", IsQuiet: false, Run: scan.RunSonar},
		{Label: "🕋 Trivy scan", IsQuiet: false, Run: scan.RunTrivy},
		{Label: "⚡ Zap scan", IsQuiet: false, Run: scan.RunZap},
	}
}

func scansFromFlag(actions []Action) []Action {
	var queue []Action
	for _, part := range strings.Split(scanFlag, ",") {
		name := strings.ToLower(strings.TrimSpace(part))
		if name == "" {
			continue
		}
		found := false
		for _, action := range actions {
			if strings.Contains(strings.ToLower(action.Label), name) {
				queue = append(queue, action)
				found = true
				break
			}
		}
		if !found {
			fmt.Fprintf(os.Stderr, "⚠️  Unknown scan type '%s'. Available: sonar, trivy, zap, full\n", name)
		}
	}
	return queue
}

func interactiveScans(actions []Action) []Action {
	labels := []string{
		actions[0].Label,
		actions[1].Label,
		actions[2].Label,
		actions[3].Label,
		"✔ Confirm & Scan",
		"🏃 Exit",
	}

	// Group: full scan (index 0) is the head that toggles the following scans.
	groups := [][]int{{0, 1, 2, 3}}

	selected, _ := ui.MultiSelectMenu("🔎 Select scans (use ↓/↑ to navigate, Enter to toggle)", labels, 4, 5, groups)

	if len(selected) == 0 {
		fmt.Fprintln(os.Stderr, "⚠️  No scan selected.")
		os.Exit(0)
	}

	var queue []Action
	for _, idx := range selected {
		if idx >= len(actions) {
			continue
		}
		queue = append(queue, actions[idx])
	}
	return queue
}
