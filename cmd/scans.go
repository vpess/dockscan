package cmd

import (
	"dockscan/internal/docker"
	"dockscan/internal/scan"
	"dockscan/internal/ui"
	"os"
	"strings"
)

type Action struct {
	Label   string
	IsQuiet bool
	Run     func(container docker.Container, prog ui.ProgressManager) error
}

func selectScan() Action {
	actions := []Action{
		{Label: "🕋 Trivy scan", IsQuiet: false, Run: scan.RunTrivy},
		{Label: "⚡ Zap scan", IsQuiet: false, Run: scan.RunZap},
		{Label: "🔬 Full scan", IsQuiet: false, Run: scan.RunFullScan},
		{Label: "🏃 Exit", IsQuiet: true, Run: func(c docker.Container, prog ui.ProgressManager) error { os.Exit(0); return nil }},
	}

	if scanFlag != "" {
		for _, action := range actions {
			if strings.Contains(strings.ToLower(action.Label), strings.ToLower(scanFlag)) {
				return action
			}
		}
	}

	var labels []string
	for _, a := range actions {
		labels = append(labels, a.Label)
	}

	idx, _ := ui.SelectMenu("🔎 Select scan", labels)
	return actions[idx]
}
