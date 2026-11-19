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

type Container struct {
	Name              string
	Port              string
	Image             string
	SourceDir         string
	ComposeService    string
	ComposeWorkingDir string
	// Running is false for stopped containers, image-only targets and project directories.
	Running bool
	// Dockerfile is the Dockerfile of a project directory target, when present.
	Dockerfile string
}

// Standalone reports whether the target is a project directory with no container or image.
func (c Container) Standalone() bool {
	return c.Image == "" && c.SourceDir != ""
}

// DirectoryContainer builds a container-less target from a project directory.
// The directory name takes the place of the container name (e.g. in report files).
func DirectoryContainer(dir string) Container {
	c := Container{Name: SafeName(filepath.Base(dir)), SourceDir: dir}
	if HasDockerfile(dir) {
		c.Dockerfile = filepath.Join(dir, dockerfileName)
	}
	return c
}

// ImageContainer builds a target that is only an image, with no container.
func ImageContainer(image string) Container {
	return Container{Name: SafeName(image), Image: image}
}

// HasDockerfile reports whether dir contains a Dockerfile.
func HasDockerfile(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, dockerfileName))
	return err == nil && !info.IsDir()
}

const dockerfileName = "Dockerfile"

var unsafeNameChars = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// SafeName makes a name usable in file names and Docker container names.
func SafeName(name string) string {
	name = strings.Trim(unsafeNameChars.ReplaceAllString(name, "-"), "-.")
	if name == "" {
		return "project"
	}
	return name
}

// HasSonarProperties reports whether dir contains sonar-project.properties.
func HasSonarProperties(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, propsFileNameStr))
	return err == nil && !info.IsDir()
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

	container := Container{
		Name:    name,
		Image:   image,
		Port:    hostPort,
		Running: true,
	}
	if len(parts) > 3 {
		container.ComposeService = parts[3]
	}
	if len(parts) > 4 {
		container.ComposeWorkingDir = parts[4]
	}
	if len(parts) > 5 && parts[5] != "" {
		container.Running = parts[5] == "running"
	}
	return container
}

func ExecContext(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	output, err := cmd.Output()
	if err != nil {
		command := "docker " + strings.Join(args, " ")

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			stderr := strings.TrimRight(string(exitErr.Stderr), "\n")
			if stderr != "" {
				return output, fmt.Errorf("%s failed: %s: %w", command, stderr, err)
			}
		}

		return output, fmt.Errorf("%s failed: %w", command, err)
	}
	return output, nil
}

// ExecToFile runs docker with stdout and stderr written to logPath.
func ExecToFile(ctx context.Context, logPath string, args ...string) error {
	logFile, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer logFile.Close()

	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker %s failed: %w", strings.Join(args, " "), err)
	}
	return nil
}

type exitCoder interface {
	ExitCode() int
}

// ExitCode returns the exit code of a failed docker command, if err carries one.
func ExitCode(err error) (int, bool) {
	var ec exitCoder
	if errors.As(err, &ec) {
		return ec.ExitCode(), true
	}
	return 0, false
}

func Exec(args ...string) ([]byte, error) {
	return ExecContext(context.Background(), args...)
}

// ListContainers lists running containers, or every container (including stopped ones) when all is true.
func ListContainers(all bool) ([]Container, error) {
	format := `{{.Names}}|{{.Ports}}|{{.Image}}|{{.Label "com.docker.compose.service"}}|{{.Label "com.docker.compose.project.working_dir"}}|{{.State}}`
	args := []string{"ps", formatParamStr, format}
	if all {
		args = append(args, "-a")
	}
	list, err := Exec(args...)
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
	if container.SourceDir != "" {
		return container.SourceDir, nil
	}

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
