package docker

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var composeFileNames = []string{
	"compose.yaml",
	"compose.yml",
	"docker-compose.yaml",
	"docker-compose.yml",
}

type ComposeService struct {
	Name          string
	ContainerName string
	HasPorts      bool
}

// FindComposeFile returns the first compose file found in dir, following the
// Compose default file precedence.
func FindComposeFile(dir string) (string, error) {
	for _, name := range composeFileNames {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", fmt.Errorf("no compose file found in %s", dir)
}

// ComposeServices returns the services declared in a compose file, preserving
// the declaration order.
func ComposeServices(path string) ([]ComposeService, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseComposeServices(data)
}

func ParseComposeServices(data []byte) ([]ComposeService, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("failed to parse compose file: %w", err)
	}
	if len(root.Content) == 0 {
		return nil, nil
	}

	doc := root.Content[0]
	servicesNode := mappingValue(doc, "services")
	if servicesNode == nil || servicesNode.Kind != yaml.MappingNode {
		return nil, nil
	}

	services := make([]ComposeService, 0, len(servicesNode.Content)/2)
	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		config := servicesNode.Content[i+1]
		service := ComposeService{Name: servicesNode.Content[i].Value}
		if cn := mappingValue(config, "container_name"); cn != nil {
			service.ContainerName = cn.Value
		}
		ports := mappingValue(config, "ports")
		service.HasPorts = ports != nil && ports.Kind == yaml.SequenceNode && len(ports.Content) > 0
		services = append(services, service)
	}
	return services, nil
}

// ComposeServicesWithPorts keeps only the services that declare at least one
// port, preserving their original order.
func ComposeServicesWithPorts(services []ComposeService) []ComposeService {
	filtered := make([]ComposeService, 0, len(services))
	for _, service := range services {
		if service.HasPorts {
			filtered = append(filtered, service)
		}
	}
	return filtered
}

// FindComposeContainer returns the running container that corresponds to a
// compose service. A container_name is matched exactly; otherwise the Compose
// service label is used, filtered by the project working directory when available.
func FindComposeContainer(service ComposeService, containers []Container, projectDir string) (Container, bool) {
	for _, container := range containers {
		if composeServiceMatches(service, container, projectDir) {
			return container, true
		}
	}
	return Container{}, false
}

func composeServiceMatches(service ComposeService, container Container, projectDir string) bool {
	if service.ContainerName != "" {
		return container.Name == service.ContainerName
	}
	if container.ComposeService != service.Name {
		return false
	}
	if projectDir != "" && container.ComposeWorkingDir != "" {
		return sameDir(container.ComposeWorkingDir, projectDir)
	}
	return true
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func sameDir(a, b string) bool {
	absA, err := filepath.Abs(a)
	if err != nil {
		absA = filepath.Clean(a)
	}
	absB, err := filepath.Abs(b)
	if err != nil {
		absB = filepath.Clean(b)
	}
	return absA == absB
}
