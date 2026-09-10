package cmd

import "testing"

func testActions() []Action {
	return []Action{
		{Label: "🔬 Full scan"},
		{Label: "📊 SonarQube scan"},
		{Label: "🕋 Trivy scan"},
		{Label: "⚡ Zap scan"},
	}
}

func TestExpandFullScanIfNeeded(t *testing.T) {
	full := []Action{{Label: "🔬 Full scan"}}

	expanded := expandFullScanIfNeeded(full, true)
	if len(expanded) != 3 {
		t.Fatalf("expected full scan expanded into 3 actions, got %d", len(expanded))
	}
	want := []string{"📊 SonarQube scan", "🕋 Trivy scan", "⚡ Zap scan"}
	for i, label := range want {
		if expanded[i].Label != label {
			t.Errorf("action %d: expected %q, got %q", i, label, expanded[i].Label)
		}
		if expanded[i].Run == nil {
			t.Errorf("action %d (%s): Run func is nil", i, label)
		}
	}

	if got := expandFullScanIfNeeded(full, false); len(got) != 1 {
		t.Errorf("sequential mode must not expand full scan, got %d actions", len(got))
	}

	multiple := testActions()
	if got := expandFullScanIfNeeded(multiple, true); len(got) != len(multiple) {
		t.Errorf("multiple actions must not be expanded, got %d", len(got))
	}

	single := []Action{{Label: "🕋 Trivy scan"}}
	if got := expandFullScanIfNeeded(single, true); len(got) != 1 || got[0].Label != "🕋 Trivy scan" {
		t.Errorf("single non-full action must be returned unchanged")
	}
}

func TestScansFromFlag(t *testing.T) {
	old := scanFlag
	defer func() { scanFlag = old }()

	actions := testActions()

	scanFlag = "trivy,zap"
	got := scansFromFlag(actions)
	if len(got) != 2 || got[0].Label != "🕋 Trivy scan" || got[1].Label != "⚡ Zap scan" {
		t.Fatalf("unexpected result for 'trivy,zap': %+v", got)
	}

	scanFlag = "FULL"
	got = scansFromFlag(actions)
	if len(got) != 1 || got[0].Label != "🔬 Full scan" {
		t.Fatalf("unexpected result for 'FULL': %+v", got)
	}

	scanFlag = "unknown"
	if got := scansFromFlag(actions); len(got) != 0 {
		t.Fatalf("unknown scan must yield no actions, got %+v", got)
	}

	scanFlag = ""
	if got := scansFromFlag(actions); len(got) != 0 {
		t.Fatalf("empty flag must yield no actions, got %+v", got)
	}
}
