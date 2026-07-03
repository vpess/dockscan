package cmd

import (
	"dockscan/internal/docker"
	"dockscan/internal/ui"
	"fmt"
	"os"
)

func selectContainer() docker.Container {
	containers, err := docker.ListContainers()
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Unable to list containers: %v\n", err)
		fmt.Fprintln(os.Stderr, "   Check that Docker is running and accessible.")
		os.Exit(1)
	}

	if containerFlag != "" {
		for _, container := range containers {
			if container.Name == containerFlag {
				return container
			}
		}
		fmt.Fprintf(os.Stderr, "⚠️  Container '%s' not found.\n", containerFlag)
		if len(containers) > 0 {
			fmt.Fprintln(os.Stderr, "   Available containers:")
			for _, c := range containers {
				fmt.Fprintf(os.Stderr, "   - %s  (image: %s, port: %s)\n", c.Name, c.Image, c.Port)
			}
		}
		os.Exit(1)
	}

	if len(containers) == 0 {
		fmt.Fprintln(os.Stderr, "⚠️  No running containers found.")
		fmt.Fprintln(os.Stderr, "   Start a container first, or check if Docker is running.")
		os.Exit(0)
	}

	var options []string
	for _, info := range containers {
		options = append(options, fmt.Sprintf("%s (Port: %s, Image: %s)", info.Name, info.Port, info.Image))
	}

	idx, _ := ui.SelectMenu("📦 Select the container", options)
	return containers[idx]
}
