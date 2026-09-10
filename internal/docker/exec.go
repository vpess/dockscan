package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type QualityGateError struct {
	Output []byte
}

func (e *QualityGateError) Error() string {
	return "Quality Gate FAILED"
}

type Container struct {
	Name      string
	Port      string
	Image     string
	SourceDir string
}

var formatParamStr string = "--format"
var propsFileNameStr string = "sonar-project.properties"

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

func ExecContext(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	output, err := cmd.Output()
	if err != nil {
		command := "docker " + strings.Join(args, " ")

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if exitErr.ExitCode() == 3 {
				return output, &QualityGateError{Output: output}
			}
			stderr := strings.TrimRight(string(exitErr.Stderr), "\n")
			if stderr != "" {
				return output, fmt.Errorf("%s failed: %s: %w", command, stderr, err)
			}
		}

		return output, fmt.Errorf("%s failed: %w", command, err)
	}
	return output, nil
}

func Exec(args ...string) ([]byte, error) {
	return ExecContext(context.Background(), args...)
}

func ListContainers() ([]Container, error) {
	list, err := Exec("ps", formatParamStr, "{{.Names}}|{{.Ports}}|{{.Image}}")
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

func GetContainerSourceDir(container Container) (string, error) {
	// 1. Try compose project working_dir label
	out, err := Exec("inspect", container.Name, formatParamStr, "{{json .Config.Labels}}")
	if err == nil {
		var labels map[string]string
		if err := json.Unmarshal(out, &labels); err == nil {
			if wd, ok := labels["com.docker.compose.project.working_dir"]; ok {
				if _, err := os.Stat(filepath.Join(wd, propsFileNameStr)); err == nil {
					return wd, nil
				}
			}
		}
	}

	// 2. Try bind mounts
	out, err = Exec("inspect", container.Name, formatParamStr, "{{json .Mounts}}")
	if err == nil {
		var mounts []struct {
			Type   string `json:"Type"`
			Source string `json:"Source"`
		}
		if err := json.Unmarshal(out, &mounts); err == nil {
			for _, m := range mounts {
				if m.Type == "bind" {
					if _, err := os.Stat(filepath.Join(m.Source, propsFileNameStr)); err == nil {
						return m.Source, nil
					}
				}
			}
		}
	}

	// 3. Fallback: CWD
	cwd, _ := os.Getwd()
	if _, err := os.Stat(filepath.Join(cwd, propsFileNameStr)); err == nil {
		return cwd, nil
	}

	return "", fmt.Errorf("%s not found for container '%s'", propsFileNameStr, container.Name)
}
