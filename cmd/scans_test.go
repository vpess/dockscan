package cmd

import (
	"reflect"
	"testing"
)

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

	expanded := expandFullScanIfNeeded(full)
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

	mixed := []Action{{Label: "🕋 Trivy scan"}, {Label: "🔬 Full scan"}}
	if got := expandFullScanIfNeeded(mixed); len(got) != 3 || got[0].Label != "🕋 Trivy scan" {
		t.Errorf("full scan must expand without duplicating selected scans, got %+v", got)
	}

	single := []Action{{Label: "🕋 Trivy scan"}}
	if got := expandFullScanIfNeeded(single); len(got) != 1 || got[0].Label != "🕋 Trivy scan" {
		t.Errorf("single non-full action must be returned unchanged")
	}
}

func TestScanMenuShortcuts(t *testing.T) {
	shortcuts := scanMenuShortcuts()

	want := map[rune][]int{
		's': {1},
		't': {2},
		'z': {3},
		'2': {1, 2},
	}
	for key, indices := range want {
		shortcut, ok := shortcuts[key]
		if !ok {
			t.Fatalf("missing shortcut %q", key)
		}
		if !reflect.DeepEqual(shortcut.Indices, indices) {
			t.Errorf("shortcut %q: expected indices %v, got %v", key, indices, shortcut.Indices)
		}
	}

	if !shortcuts['2'].Exclusive || !shortcuts['2'].MoveToConfirm {
		t.Error("shortcut '2' must replace the selection and move to Confirm")
	}
	for _, key := range []rune{'s', 't', 'z'} {
		if shortcuts[key].Exclusive || shortcuts[key].MoveToConfirm {
			t.Errorf("shortcut %q must only toggle its scan", key)
		}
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

func TestOnlySonarRequested(t *testing.T) {
	defer func(old string) { scanFlag = old }(scanFlag)

	cases := map[string]bool{"sonar": true, "Sonar, sonar": true, "": false, "sonar,trivy": false, "full": false}
	for flagValue, want := range cases {
		scanFlag = flagValue
		if got := onlySonarRequested(); got != want {
			t.Errorf("scan=%q: expected %v, got %v", flagValue, want, got)
		}
	}
}
