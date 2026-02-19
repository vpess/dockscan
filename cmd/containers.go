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
		fmt.Printf("❌ Error to list containers: %v\n", err)
		os.Exit(1)
	}

	if containerFlag != "" {
		for _, container := range containers {
			if container.Name == containerFlag {
				return container
			}
		}
		fmt.Printf("⚠️  Container '%s' not found.\n", containerFlag)
	}

	if len(containers) == 0 {
		fmt.Println("⚠️  No running containers found. Try again.")
		os.Exit(0)
	}

	var options []string
	for _, info := range containers {
		options = append(options, fmt.Sprintf("%s (Port: %s, Image: %s)", info.Name, info.Port, info.Image))
	}

	idx, _ := ui.SelectMenu("📦 Select the container", options)
	return containers[idx]
}
