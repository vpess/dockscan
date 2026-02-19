package ui

import (
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
)

func SelectMenu(label string, options []string) (int, string) {
	templates := &promptui.SelectTemplates{
		Label: "{{ . }}",
	}

	prompt := promptui.Select{
		Label:     label,
		Items:     options,
		Size:      len(options),
		Templates: templates,
	}

	idx, result, err := prompt.Run()

	if err != nil {
		fmt.Println("\n👋 Leaving...")
		os.Exit(0)
	}

	return idx, result
}
