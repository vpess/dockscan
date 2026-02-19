package docker

import (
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
	cmd := exec.Command("docker", args...)
	return cmd.Output()
}

func ListContainers() ([]Container, error) {
	list, err := Exec("ps", "--format", "{{.Names}}|{{.Ports}}|{{.Image}}")
	if err != nil {
		return nil, err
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
