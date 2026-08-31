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

// groupOf returns the index of the group containing i, or -1.
func groupOf(groups [][]int, i int) int {
	for gi, group := range groups {
		for _, m := range group {
			if m == i {
				return gi
			}
		}
	}
	return -1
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

// MultiSelectMenu shows a checkbox-style menu. options[doneIdx] finishes the
// loop and returns the indices that were toggled on, in selection order.
// Selecting options[exitIdx] exits the app. Groups link indices together: the
// first index of a group is a head (e.g. "full scan") that checks or unchecks
// every member. The head itself is never returned; its checked state is derived
// from its members.
func MultiSelectMenu(label string, options []string, doneIdx, exitIdx int, groups [][]int) ([]int, error) {
	selected := make([]bool, len(options))
	var order []int

	groupChecked := func(gi int) bool {
		for _, m := range groups[gi][1:] {
			if !selected[m] {
				return false
			}
		}
		return true
	}

	for {
		items := make([]string, len(options))
		for i, opt := range options {
			if i == doneIdx || i == exitIdx {
				items[i] = opt
				continue
			}
			checked := selected[i]
			if gi := groupOf(groups, i); gi >= 0 && groups[gi][0] == i {
				checked = groupChecked(gi)
			}
			mark := " "
			if checked {
				mark = "x"
			}
			items[i] = fmt.Sprintf("[%s] %s", mark, opt)
		}

		prompt := promptui.Select{
			Label:        label,
			Items:        items,
			Size:         len(items),
			Templates:    templates(),
			HideSelected: true,
		}

		idx, _, err := prompt.Run()
		if err != nil {
			fmt.Println("\n👋 Leaving...")
			os.Exit(0)
		}

		if idx == exitIdx {
			os.Exit(0)
		}

		if idx == doneIdx {
			return order, nil
		}

		if gi := groupOf(groups, idx); gi >= 0 && groups[gi][0] == idx {
			check := !groupChecked(gi)
			for _, m := range groups[gi][1:] {
				selected[m] = check
				if check {
					if !inOrder(order, m) {
						order = append(order, m)
					}
				} else {
					order = removeIdx(order, m)
				}
			}
			continue
		}

		if selected[idx] {
			selected[idx] = false
			order = removeIdx(order, idx)
		} else {
			selected[idx] = true
			order = append(order, idx)
		}
	}
}
