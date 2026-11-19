package cmd

import (
	"dockscan/internal/docker"
	"dockscan/internal/ui"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func selectContainer() docker.Container {
	cwd, _ := os.Getwd()
	hasProps := cwd != "" && docker.HasSonarProperties(cwd)
	hasDockerfile := cwd != "" && docker.HasDockerfile(cwd)
	dirMode := hasProps || hasDockerfile

	if containerFlag == "" && dirMode && scansServedByDirectory(scanFlag, hasProps, hasDockerfile) {
		return docker.DirectoryContainer(cwd)
	}

	// With -c, stopped containers are accepted too.
	containers, err := docker.ListContainers(containerFlag != "")
	if err != nil {
		if dirMode && containerFlag == "" {
			return directoryOrExit(cwd, err)
		}
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		fmt.Fprintln(os.Stderr, "   Check that Docker is running and accessible.")
		os.Exit(1)
	}

	if containerFlag != "" {
		return resolveContainerFlag(containerFlag, containers, docker.ImageExists)
	}

	if scanFlag != "" {
		if container, ok := containerFromCompose(containers); ok {
			return container
		}
	}

	if dirMode {
		return interactiveContainerSelectionWithDir(containers, cwd, hasProps, hasDockerfile)
	}
	return interactiveContainerSelection(containers)
}

// scansServedByDirectory reports whether every scan in the --scan value can run from the
// current directory: sonar needs sonar-project.properties and trivy needs a Dockerfile.
func scansServedByDirectory(scans string, hasProps, hasDockerfile bool) bool {
	found := false
	for _, part := range strings.Split(scans, ",") {
		name := strings.ToLower(strings.TrimSpace(part))
		if name == "" {
			continue
		}
		switch {
		case name == "sonar" && hasProps:
		case name == "trivy" && hasDockerfile:
		case name == "full":
		default:
			return false
		}
		found = true
	}
	return found
}

// directoryOrExit falls back to the project directory when Docker cannot list containers.
func directoryOrExit(cwd string, listErr error) docker.Container {
	fmt.Fprintf(os.Stderr, "⚠️  %v\n", listErr)
	fmt.Fprintf(os.Stderr, "   Using the current directory (%s); SonarQube and Trivy (Dockerfile) are available.\n", filepath.Base(cwd))
	return docker.DirectoryContainer(cwd)
}

// resolveContainerFlag resolves -c as a container (running or stopped) and, failing that,
// as an image, which Trivy can scan without a container (pulling it when needed).
func resolveContainerFlag(value string, containers []docker.Container, imageExists func(string) bool) docker.Container {
	for _, container := range containers {
		if container.Name == value {
			if !container.Running && !quietFlag {
				fmt.Fprintf(os.Stderr, "ℹ️  Container '%s' is not running: ZAP is unavailable.\n", value)
			}
			return container
		}
	}

	if !quietFlag && !imageExists(value) {
		fmt.Fprintf(os.Stderr, "ℹ️  '%s' is not a known container or local image; Trivy will try to pull it as an image.\n", value)
	}
	return docker.ImageContainer(value)
}

// containerFromCompose resolves the container from a compose file in the
// current directory. It returns false when there is no compose file or it
// cannot be used, so the caller can fall back to the interactive menu.
func containerFromCompose(containers []docker.Container) (docker.Container, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return docker.Container{}, false
	}

	composePath, err := docker.FindComposeFile(cwd)
	if err != nil {
		return docker.Container{}, false
	}

	services, err := docker.ComposeServices(composePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  Could not read %s: %v\n", composePath, err)
		fmt.Fprintln(os.Stderr, "   Falling back to the interactive container menu.")
		return docker.Container{}, false
	}
	services = docker.ComposeServicesWithPorts(services)
	if len(services) == 0 {
		fmt.Fprintf(os.Stderr, "⚠️  No services with 'ports' defined found in %s.\n", composePath)
		fmt.Fprintln(os.Stderr, "   Falling back to the interactive container menu.")
		return docker.Container{}, false
	}

	type resolvedService struct {
		service   docker.ComposeService
		container docker.Container
		running   bool
	}

	resolved := make([]resolvedService, len(services))
	for i, service := range services {
		container, ok := docker.FindComposeContainer(service, containers, cwd)
		resolved[i] = resolvedService{service: service, container: container, running: ok}
	}

	if len(resolved) == 1 {
		if !resolved[0].running {
			fmt.Fprintf(os.Stderr, "❌ Container for service '%s' from %s is not running.\n", resolved[0].service.Name, filepath.Base(composePath))
			printAvailableContainers(containers)
			os.Exit(1)
		}
		return resolved[0].container, true
	}

	if !quietFlag {
		fmt.Fprintf(os.Stderr, "ℹ️  More than one service/container found in %s.\n", filepath.Base(composePath))
		fmt.Fprintln(os.Stderr, "   Showing the menu so you can choose which one to scan.")
	}

	options := make([]string, len(resolved))
	for i, item := range resolved {
		if item.running {
			options[i] = fmt.Sprintf("%s (Container: %s, Port: %s, Image: %s)", item.service.Name, item.container.Name, item.container.Port, item.container.Image)
		} else {
			options[i] = fmt.Sprintf("%s (not running)", item.service.Name)
		}
	}

	idx, _ := ui.SelectMenu("📦 Select the compose service to scan", options)
	if !resolved[idx].running {
		fmt.Fprintf(os.Stderr, "❌ Container for service '%s' from %s is not running.\n", resolved[idx].service.Name, filepath.Base(composePath))
		printAvailableContainers(containers)
		os.Exit(1)
	}
	return resolved[idx].container, true
}

func interactiveContainerSelection(containers []docker.Container) docker.Container {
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

func interactiveContainerSelectionWithDir(containers []docker.Container, cwd string, hasProps, hasDockerfile bool) docker.Container {
	var enabled []string
	if hasProps {
		enabled = append(enabled, "SonarQube")
	}
	if hasDockerfile {
		enabled = append(enabled, "Trivy (builds the Dockerfile)")
	}
	dirOption := fmt.Sprintf("📁 Current directory (%s) - %s, no container", filepath.Base(cwd), strings.Join(enabled, " + "))
	options := []string{dirOption}
	for _, info := range containers {
		options = append(options, fmt.Sprintf("%s (Port: %s, Image: %s)", info.Name, info.Port, info.Image))
	}

	idx, _ := ui.SelectMenu("📦 Select the container", options)
	if idx == 0 {
		return docker.DirectoryContainer(cwd)
	}
	return containers[idx-1]
}

func printAvailableContainers(containers []docker.Container) {
	if len(containers) == 0 {
		return
	}
	fmt.Fprintln(os.Stderr, "   Available containers:")
	for _, c := range containers {
		fmt.Fprintf(os.Stderr, "   - %s  (image: %s, port: %s)\n", c.Name, c.Image, c.Port)
	}
}
