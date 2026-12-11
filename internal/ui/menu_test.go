package ui

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/chzyer/readline"
)

func TestQuitKeyStdin(t *testing.T) {
	reader := quitKeyStdin{Reader: bytes.NewBufferString("jkq")}
	buf := make([]byte, 3)

	n, err := reader.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(buf[:n]), "jk\x03"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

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

func newTestMenuState() *menuState {
	options, groups := menuFixture()
	return &menuState{
		options:  options,
		selected: make([]bool, len(options)),
		doneIdx:  4,
		exitIdx:  5,
		groups:   groups,
		shortcuts: map[rune]MenuShortcut{
			's': {Indices: []int{1}},
			't': {Indices: []int{2}},
			'z': {Indices: []int{3}},
			'2': {Indices: []int{1, 2}, Exclusive: true, MoveToConfirm: true},
		},
	}
}

func TestMenuStatePresetSelectsSonarAndTrivy(t *testing.T) {
	state := newTestMenuState()
	state.selected[3] = true
	state.order = []int{3}

	state.handleKey('2')

	if state.cursor != state.doneIdx {
		t.Fatalf("expected cursor on Confirm (%d), got %d", state.doneIdx, state.cursor)
	}
	wantSelected := []bool{false, true, true, false, false, false}
	if !reflect.DeepEqual(state.selected, wantSelected) {
		t.Fatalf("expected only Sonar and Trivy selected, got %v", state.selected)
	}
	if !reflect.DeepEqual(state.order, []int{1, 2}) {
		t.Fatalf("expected selection order [1 2], got %v", state.order)
	}
	if state.done {
		t.Fatal("preset must not confirm the scan")
	}
}

func TestMenuStateScanShortcutsToggleWithoutMoving(t *testing.T) {
	state := newTestMenuState()
	state.cursor = 3

	state.handleKey('s')
	state.handleKey('t')
	state.handleKey('z')

	if !state.selected[1] || !state.selected[2] || !state.selected[3] {
		t.Fatalf("expected all scan shortcuts to select their scans, got %v", state.selected)
	}
	if state.cursor != 3 {
		t.Fatalf("expected cursor to stay at 3, got %d", state.cursor)
	}

	state.handleKey('t')
	if state.selected[2] {
		t.Fatal("expected 't' to toggle Trivy off")
	}
}

func TestMenuStateVimNavigation(t *testing.T) {
	state := newTestMenuState()

	state.handleKey('j')
	state.handleKey('l')
	if state.cursor != 2 {
		t.Fatalf("expected cursor at 2 after j/l, got %d", state.cursor)
	}

	state.handleKey('k')
	state.handleKey('h')
	if state.cursor != 0 {
		t.Fatalf("expected cursor at 0 after k/h, got %d", state.cursor)
	}

	state.handleKey('h')
	if state.cursor != 0 {
		t.Fatalf("expected cursor to stay at 0, got %d", state.cursor)
	}

	for i := 0; i < len(state.options)+2; i++ {
		state.handleKey('j')
	}
	if state.cursor != len(state.options)-1 {
		t.Fatalf("expected cursor to stop at the last item, got %d", state.cursor)
	}
}

func TestMenuStateEnterOnGroupSelectsAllAndMovesToConfirm(t *testing.T) {
	state := newTestMenuState()

	state.handleKey(readline.CharEnter)
	if !reflect.DeepEqual(state.order, []int{1, 2, 3}) {
		t.Fatalf("expected group members in order, got %v", state.order)
	}
	if state.cursor != state.doneIdx {
		t.Fatalf("expected cursor on Confirm, got %d", state.cursor)
	}

	state.cursor = 0
	state.handleKey(readline.CharEnter)
	if len(state.order) != 0 {
		t.Fatalf("expected group to be unchecked, got %v", state.order)
	}
}

func TestMenuStateEnterConfirmsAndQuit(t *testing.T) {
	state := newTestMenuState()
	state.cursor = state.doneIdx

	state.handleKey(readline.CharEnter)
	if !state.done {
		t.Fatal("expected Enter on Confirm to finish the menu")
	}

	state = newTestMenuState()
	state.handleKey('q')
	if !state.quit || state.done {
		t.Fatalf("expected q to quit without confirming, got done=%v quit=%v", state.done, state.quit)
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
