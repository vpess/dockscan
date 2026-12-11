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
	Label string
	Run   func(ctx context.Context, container docker.Container, prog ui.ProgressManager) error
}

func selectScans() []Action {
	actions := []Action{
		{Label: fullScanLabel},
		{Label: "📊 SonarQube scan", Run: scan.RunSonar},
		{Label: "🕋 Trivy scan", Run: scan.RunTrivy},
		{Label: "⚡ Zap scan", Run: scan.RunZap},
	}

	if scanFlag != "" {
		if queue := scansFromFlag(actions); len(queue) > 0 {
			return queue
		}
		fmt.Fprintln(os.Stderr, "   Showing interactive menu.")
	}

	return interactiveScans(actions)
}

const (
	fullScanLabel = "🔬 Full scan"
	zapScanLabel  = "⚡ Zap scan"
)

func fullScanMembers() []Action {
	return []Action{
		{Label: "📊 SonarQube scan", Run: scan.RunSonar},
		{Label: "🕋 Trivy scan", Run: scan.RunTrivy},
		{Label: "⚡ Zap scan", Run: scan.RunZap},
	}
}

// expandFullScanIfNeeded replaces the full scan entry by its member scans,
// skipping scans that were already selected.
func expandFullScanIfNeeded(actions []Action) []Action {
	seen := make(map[string]bool)
	var out []Action
	add := func(a Action) {
		if !seen[a.Label] {
			seen[a.Label] = true
			out = append(out, a)
		}
	}
	for _, a := range actions {
		if a.Label != fullScanLabel {
			add(a)
			continue
		}
		for _, m := range fullScanMembers() {
			add(m)
		}
	}
	return out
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

func scanMenuShortcuts() map[rune]ui.MenuShortcut {
	return map[rune]ui.MenuShortcut{
		's': {Indices: []int{1}},
		't': {Indices: []int{2}},
		'z': {Indices: []int{3}},
		'2': {Indices: []int{1, 2}, Exclusive: true, MoveToConfirm: true},
	}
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

	selected, _ := ui.MultiSelectMenu("🔎 Select scans (↑/↓ or j/k move, Enter toggle, s/t/z scans, 2 = Sonar+Trivy, q quit)", labels, 4, 5, groups, scanMenuShortcuts())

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
