package cmd

import (
	"dockscan/internal/docker"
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

func TestScansServedByDirectory(t *testing.T) {
	cases := []struct {
		scans         string
		props, docker bool
		want          bool
	}{
		{"sonar", true, false, true},
		{"sonar", false, true, false},
		{"trivy", false, true, true},
		{"trivy", true, false, false},
		{"Sonar, trivy", true, true, true},
		{"sonar,zap", true, true, false},
		{"full", true, false, true},
		{"", true, true, false},
	}
	for _, c := range cases {
		if got := scansServedByDirectory(c.scans, c.props, c.docker); got != c.want {
			t.Errorf("%q props=%v dockerfile=%v: expected %v, got %v", c.scans, c.props, c.docker, c.want, got)
		}
	}
}

func TestResolveContainerFlag(t *testing.T) {
	containers := []docker.Container{
		{Name: "web", Image: "nginx:latest", Running: true},
		{Name: "old", Image: "app:1", Running: false},
	}
	never := func(string) bool { return false }

	if got := resolveContainerFlag("old", containers, never); got.Name != "old" || got.Running {
		t.Errorf("expected stopped container, got %+v", got)
	}
	got := resolveContainerFlag("nginx:alpine", containers, never)
	if got.Image != "nginx:alpine" || got.Name != "nginx-alpine" || got.Running {
		t.Errorf("expected image-only target, got %+v", got)
	}
}

func TestSkipUnavailableScans(t *testing.T) {
	actions := []Action{{Label: "📊 SonarQube scan"}, {Label: zapScanLabel}}

	if got := skipUnavailableScans(docker.Container{}, actions, true); len(got) != 1 {
		t.Errorf("zap must be skipped for non-running target from full, got %+v", got)
	}
	if got := skipUnavailableScans(docker.Container{}, actions, false); len(got) != 2 {
		t.Errorf("explicit zap must be kept, got %+v", got)
	}
	if got := skipUnavailableScans(docker.Container{Running: true}, actions, true); len(got) != 2 {
		t.Errorf("zap must run for running container, got %+v", got)
	}
}
