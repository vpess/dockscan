package docker

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type Container struct {
	Name  string
	Port  string
	Image string
}

func ContainerInfo(rawLine string) Container {
	parts := strings.Split(rawLine, "|")
	if len(parts) < 3 {
		return Container{Name: "unknown", Image: "unknown", Port: "N/A"}
	}

	name := parts[0]
	image := parts[2]

	portsRaw := ""
	if len(parts) > 1 {
		portsRaw = parts[1]
	}

	re := regexp.MustCompile(`:(\d+)->`)
	match := re.FindStringSubmatch(portsRaw)

	hostPort := "N/A"
	if len(match) > 1 {
		hostPort = match[1]
	}

	return Container{
		Name:  name,
		Image: image,
		Port:  hostPort,
	}
}

func Exec(args ...string) ([]byte, error) {
	cmdStr := "docker " + strings.Join(args, " ")
	cmd := exec.Command("docker", args...)
	output, err := cmd.Output()
	if err != nil {
		var stderr string
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			stderr = strings.TrimRight(string(exitErr.Stderr), "\n")
		}
		if stderr != "" {
			return output, fmt.Errorf("%s\n  stderr: %s\n  exit: %w", cmdStr, stderr, err)
		}
		return output, fmt.Errorf("%s\n  exit: %w", cmdStr, err)
	}
	return output, nil
}

func ListContainers() ([]Container, error) {
	list, err := Exec("ps", "--format", "{{.Names}}|{{.Ports}}|{{.Image}}")
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(list)), "\n")
	var result []Container

	for _, line := range lines {
		if line == "" {
			continue
		}
		result = append(result, ContainerInfo(line))
	}

	return result, nil
}
