package docker

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Overridable in tests.
var (
	runDocker       = ExecContext
	runDockerToFile = ExecToFile
)

var nonImageNameChars = regexp.MustCompile(`[^a-z0-9]+`)

// ImageTag returns a unique, valid image tag for a build of the given directory.
func ImageTag(dir string) string {
	name := strings.Trim(nonImageNameChars.ReplaceAllString(strings.ToLower(dir), "-"), "-")
	if name == "" {
		name = "project"
	}
	return fmt.Sprintf("dockscan-%s:%d", name, time.Now().UnixNano())
}

// ImageExists reports whether the image is present in the local Docker daemon.
func ImageExists(image string) bool {
	_, err := Exec("image", "inspect", image)
	return err == nil
}

// BuildImage builds the Dockerfile in dir and returns the image tag. The build output goes to logPath.
// The caller must remove the image with RemoveImage.
func BuildImage(ctx context.Context, dir, name, logPath string) (string, error) {
	tag := ImageTag(name)
	if err := runDockerToFile(ctx, logPath, "build", "-t", tag, dir); err != nil {
		RemoveImage(tag)
		return "", err
	}
	return tag, nil
}

// RemoveImage removes an image even when the scan context was canceled.
func RemoveImage(tag string) error {
	_, err := runDocker(context.Background(), "rmi", "-f", tag)
	return err
}
