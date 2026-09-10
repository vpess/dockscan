package ui

import (
	"reflect"
	"testing"
)

func menuFixture() ([]string, [][]int) {
	options := []string{
		"🔬 Full scan",
		"📊 SonarQube scan",
		"🕋 Trivy scan",
		"⚡ Zap scan",
		"✔ Confirm & Scan",
		"🏃 Exit",
	}
	groups := [][]int{{0, 1, 2, 3}}
	return options, groups
}

func TestIsGroupHead(t *testing.T) {
	_, groups := menuFixture()

	if gi, ok := isGroupHead(groups, 0); !ok || gi != 0 {
		t.Fatalf("expected index 0 to be a group head, got (%d, %v)", gi, ok)
	}
	if _, ok := isGroupHead(groups, 1); ok {
		t.Fatal("expected index 1 to not be a group head")
	}
	if _, ok := isGroupHead(groups, 5); ok {
		t.Fatal("expected index 5 to not be a group head")
	}
}

func TestBuildMenuItems(t *testing.T) {
	options, groups := menuFixture()
	selected := make([]bool, len(options))

	items := buildMenuItems(options, selected, 4, 5, groups)

	want := []string{
		"[ ] 🔬 Full scan",
		"[ ] 📊 SonarQube scan",
		"[ ] 🕋 Trivy scan",
		"[ ] ⚡ Zap scan",
		"✔ Confirm & Scan",
		"🏃 Exit",
	}
	if !reflect.DeepEqual(items, want) {
		t.Fatalf("got %v, want %v", items, want)
	}

	selected[1], selected[2], selected[3] = true, true, true
	items = buildMenuItems(options, selected, 4, 5, groups)

	if items[0] != "[x] 🔬 Full scan" {
		t.Fatalf("expected group head to be checked, got %q", items[0])
	}
	if items[1] != "[x] 📊 SonarQube scan" {
		t.Fatalf("expected member to be checked, got %q", items[1])
	}
}

func TestGroupChecked(t *testing.T) {
	selected := []bool{false, true, false, true}
	group := []int{0, 1, 2, 3}

	if groupChecked(selected, group) {
		t.Fatal("expected group to be unchecked")
	}

	selected[2] = true
	if !groupChecked(selected, group) {
		t.Fatal("expected group to be checked")
	}
}

func TestToggleGroup(t *testing.T) {
	selected := make([]bool, 4)
	group := []int{0, 1, 2, 3}
	var order []int

	if checked := toggleGroup(selected, &order, group); !checked {
		t.Fatal("expected group to be checked after first toggle")
	}
	if !reflect.DeepEqual(order, []int{1, 2, 3}) {
		t.Fatalf("unexpected order after checking group: %v", order)
	}

	if checked := toggleGroup(selected, &order, group); checked {
		t.Fatal("expected group to be unchecked after second toggle")
	}
	if len(order) != 0 {
		t.Fatalf("expected empty order after unchecking group, got %v", order)
	}
	for _, m := range group[1:] {
		if selected[m] {
			t.Fatalf("expected member %d to be unselected", m)
		}
	}
}

func TestToggleOption(t *testing.T) {
	selected := make([]bool, 3)
	var order []int

	toggleOption(selected, &order, 1)
	if !selected[1] || !reflect.DeepEqual(order, []int{1}) {
		t.Fatalf("unexpected state after selecting option: selected=%v order=%v", selected, order)
	}

	toggleOption(selected, &order, 1)
	if selected[1] || len(order) != 0 {
		t.Fatalf("unexpected state after deselecting option: selected=%v order=%v", selected, order)
	}

	toggleOption(selected, &order, 0)
	toggleOption(selected, &order, 2)
	toggleOption(selected, &order, 1)
	if !reflect.DeepEqual(order, []int{0, 2, 1}) {
		t.Fatalf("expected selection order to be preserved, got %v", order)
	}
}
