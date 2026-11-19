package ui

import (
	"fmt"
	"io"
	"os"

	"github.com/chzyer/readline"
	"github.com/manifoldco/promptui"
	"github.com/manifoldco/promptui/screenbuf"
)

const (
	hideCursor = "\033[?25l"
	showCursor = "\033[?25h"
)

func templates() *promptui.SelectTemplates {
	return &promptui.SelectTemplates{
		Label: "{{ . }}",
	}
}

// quitKeyStdin turns a typed "q" into Ctrl+C, which promptui handles as an
// interrupt, so the single-select menus can be closed with q.
type quitKeyStdin struct {
	io.Reader
}

func (quitKeyStdin) Close() error { return nil }

func (r quitKeyStdin) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	for i := 0; i < n; i++ {
		if p[i] == 'q' {
			p[i] = byte(readline.CharInterrupt)
		}
	}
	return n, err
}

func SelectMenu(label string, options []string) (int, string) {
	prompt := promptui.Select{
		Label:     label,
		Items:     options,
		Size:      len(options),
		Templates: templates(),
		Stdin:     quitKeyStdin{Reader: os.Stdin},
	}

	idx, result, err := prompt.Run()

	if err != nil {
		fmt.Println("\n👋 Leaving...")
		os.Exit(0)
	}

	return idx, result
}

func inOrder(order []int, idx int) bool {
	for _, o := range order {
		if o == idx {
			return true
		}
	}
	return false
}

func removeIdx(order []int, idx int) []int {
	for i, o := range order {
		if o == idx {
			return append(order[:i], order[i+1:]...)
		}
	}
	return order
}

// isGroupHead reports whether idx is the head of a group and returns its index.
func isGroupHead(groups [][]int, idx int) (int, bool) {
	for gi, group := range groups {
		if len(group) > 0 && group[0] == idx {
			return gi, true
		}
	}
	return -1, false
}

// groupChecked reports whether every member after the head is selected.
func groupChecked(selected []bool, group []int) bool {
	for _, m := range group[1:] {
		if !selected[m] {
			return false
		}
	}
	return true
}

func formatMenuItem(opt string, checked bool) string {
	mark := " "
	if checked {
		mark = "x"
	}
	return fmt.Sprintf("[%s] %s", mark, opt)
}

func buildMenuItems(options []string, selected []bool, doneIdx, exitIdx int, groups [][]int) []string {
	items := make([]string, len(options))

	for i, opt := range options {
		if i == doneIdx || i == exitIdx {
			items[i] = opt
			continue
		}

		checked := selected[i]
		if gi, ok := isGroupHead(groups, i); ok {
			checked = groupChecked(selected, groups[gi])
		}
		items[i] = formatMenuItem(opt, checked)
	}

	return items
}

// toggleGroup checks or unchecks every member of the group, keeping the
// selection order in sync. It returns the new checked state of the group.
func toggleGroup(selected []bool, order *[]int, group []int) bool {
	checked := !groupChecked(selected, group)

	for _, m := range group[1:] {
		selected[m] = checked
		if checked {
			if !inOrder(*order, m) {
				*order = append(*order, m)
			}
		} else {
			*order = removeIdx(*order, m)
		}
	}

	return checked
}

func toggleOption(selected []bool, order *[]int, idx int) {
	if selected[idx] {
		selected[idx] = false
		*order = removeIdx(*order, idx)
		return
	}

	selected[idx] = true
	*order = append(*order, idx)
}

// MenuShortcut describes a key that changes the selection without moving the
// cursor. Exclusive shortcuts replace the current selection.
type MenuShortcut struct {
	Indices       []int
	Exclusive     bool
	MoveToConfirm bool
}

type menuState struct {
	options   []string
	selected  []bool
	order     []int
	cursor    int
	doneIdx   int
	exitIdx   int
	groups    [][]int
	shortcuts map[rune]MenuShortcut
	done      bool
	quit      bool
}

func (s *menuState) moveUp() {
	if s.cursor > 0 {
		s.cursor--
	}
}

func (s *menuState) moveDown() {
	if s.cursor < len(s.options)-1 {
		s.cursor++
	}
}

func (s *menuState) enter() {
	switch {
	case s.cursor == s.exitIdx:
		s.quit = true
	case s.cursor == s.doneIdx:
		s.done = true
	default:
		if gi, ok := isGroupHead(s.groups, s.cursor); ok {
			if toggleGroup(s.selected, &s.order, s.groups[gi]) {
				s.cursor = s.doneIdx
			}
			return
		}
		toggleOption(s.selected, &s.order, s.cursor)
	}
}

func (s *menuState) applyShortcut(shortcut MenuShortcut) {
	if shortcut.Exclusive {
		s.selected = make([]bool, len(s.options))
		s.order = nil
	}

	for _, idx := range shortcut.Indices {
		if idx < 0 || idx >= len(s.options) {
			continue
		}
		if shortcut.Exclusive {
			if !s.selected[idx] {
				s.selected[idx] = true
				s.order = append(s.order, idx)
			}
			continue
		}
		toggleOption(s.selected, &s.order, idx)
	}

	if shortcut.MoveToConfirm {
		s.cursor = s.doneIdx
	}
}

func (s *menuState) handleKey(key rune) {
	switch key {
	case readline.CharPrev, 'k', 'h':
		s.moveUp()
	case readline.CharNext, 'j', 'l':
		s.moveDown()
	case readline.CharEnter, readline.CharCtrlJ:
		s.enter()
	case 'q':
		s.quit = true
	default:
		if shortcut, ok := s.shortcuts[key]; ok {
			s.applyShortcut(shortcut)
		}
	}
}

func renderMenu(sb *screenbuf.ScreenBuf, label string, state *menuState) {
	sb.Reset()
	_, _ = sb.WriteString(label)

	items := buildMenuItems(state.options, state.selected, state.doneIdx, state.exitIdx, state.groups)
	for i, item := range items {
		prefix := "  "
		if i == state.cursor {
			prefix = "> "
		}
		_, _ = sb.WriteString(prefix + item)
	}
	_ = sb.Flush()
}

// MultiSelectMenu shows a checkbox-style menu. options[doneIdx] finishes the
// loop and returns the indices that were toggled on, in selection order.
// Selecting options[exitIdx] exits the app. Groups link indices together: the
// first index of a group is a head (e.g. "full scan") that checks or unchecks
// every member. The head itself is never returned; its checked state is derived
// from its members. Shortcuts change the selection directly; exclusive
// shortcuts replace it, and MoveToConfirm places the cursor on options[doneIdx].
func MultiSelectMenu(label string, options []string, doneIdx, exitIdx int, groups [][]int, shortcuts map[rune]MenuShortcut) ([]int, error) {
	if len(options) == 0 {
		return nil, nil
	}

	state := &menuState{
		options:   options,
		selected:  make([]bool, len(options)),
		doneIdx:   doneIdx,
		exitIdx:   exitIdx,
		groups:    groups,
		shortcuts: shortcuts,
	}

	var (
		rl *readline.Instance
		sb *screenbuf.ScreenBuf
	)

	input := readline.NewCancelableStdin(os.Stdin)
	cfg := &readline.Config{
		Stdin:                  input,
		Prompt:                 "",
		HistoryLimit:           -1,
		UniqueEditLine:         true,
		DisableAutoSaveHistory: true,
	}
	cfg.Listener = readline.FuncListener(func(_ []rune, _ int, key rune) ([]rune, int, bool) {
		if key != 0 && !state.done && !state.quit {
			state.handleKey(key)
			// q does not end Readline by itself, so close the cancelable stdin
			// to unblock the terminal reader.
			if state.quit && key != readline.CharEnter && key != readline.CharCtrlJ {
				_ = input.Close()
			}
		}
		if !state.done && !state.quit {
			renderMenu(sb, label, state)
		}
		return nil, 0, true
	})

	var err error
	rl, err = readline.NewEx(cfg)
	if err != nil {
		return nil, err
	}
	sb = screenbuf.New(rl)

	_, _ = rl.Write([]byte(hideCursor))

	for {
		if _, err := rl.Readline(); err != nil {
			sb.Clear()
			_ = sb.Flush()
			_, _ = rl.Write([]byte(showCursor))
			_ = rl.Close()
			_ = input.Close()
			fmt.Println("\n👋 Leaving...")
			os.Exit(0)
		}
		if state.done || state.quit {
			break
		}
	}

	sb.Clear()
	_ = sb.Flush()
	_, _ = rl.Write([]byte(showCursor))
	_ = rl.Close()
	_ = input.Close()

	if state.quit {
		fmt.Println("\n👋 Leaving...")
		os.Exit(0)
	}

	return state.order, nil
}
