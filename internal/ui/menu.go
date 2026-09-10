package ui

import (
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
)

func templates() *promptui.SelectTemplates {
	return &promptui.SelectTemplates{
		Label: "{{ . }}",
	}
}

func SelectMenu(label string, options []string) (int, string) {
	prompt := promptui.Select{
		Label:     label,
		Items:     options,
		Size:      len(options),
		Templates: templates(),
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

func runMultiSelect(label string, items []string, cursorPosition int) (int, error) {
	prompt := promptui.Select{
		Label:        label,
		Items:        items,
		Size:         len(items),
		Templates:    templates(),
		HideSelected: true,
		CursorPos:    cursorPosition,
	}

	idx, _, err := prompt.Run()
	return idx, err
}

func handleMenuError(err error) {
	if err != nil {
		fmt.Println("\n👋 Leaving...")
		os.Exit(0)
	}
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

// MultiSelectMenu shows a checkbox-style menu. options[doneIdx] finishes the
// loop and returns the indices that were toggled on, in selection order.
// Selecting options[exitIdx] exits the app. Groups link indices together: the
// first index of a group is a head (e.g. "full scan") that checks or unchecks
// every member. The head itself is never returned; its checked state is derived
// from its members.
func MultiSelectMenu(label string, options []string, doneIdx, exitIdx int, groups [][]int) ([]int, error) {
	selected := make([]bool, len(options))
	var order []int
	cursorPosition := 0

	for {
		items := buildMenuItems(options, selected, doneIdx, exitIdx, groups)
		idx, err := runMultiSelect(label, items, cursorPosition)
		handleMenuError(err)

		cursorPosition = idx

		if idx == exitIdx {
			os.Exit(0)
		}

		if idx == doneIdx {
			return order, nil
		}

		if gi, ok := isGroupHead(groups, idx); ok {
			if toggleGroup(selected, &order, groups[gi]) {
				cursorPosition = doneIdx
			}
			continue
		}

		toggleOption(selected, &order, idx)
	}
}
