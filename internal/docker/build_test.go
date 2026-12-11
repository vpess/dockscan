package docker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestImageTagIsValid(t *testing.T) {
	tag := ImageTag("My_Project..App")
	if !regexp.MustCompile(`^dockscan-[a-z0-9-]+:\d+$`).MatchString(tag) {
		t.Fatalf("invalid tag %q", tag)
	}
	if ImageTag("x") == ImageTag("x") {
		t.Fatal("tags must be unique")
	}
}

func TestBuildImageRemovesImageOnFailure(t *testing.T) {
	oldRun, oldFile := runDocker, runDockerToFile
	defer func() { runDocker, runDockerToFile = oldRun, oldFile }()

	var removed []string
	runDockerToFile = func(context.Context, string, ...string) error { return errors.New("boom") }
	runDocker = func(_ context.Context, args ...string) ([]byte, error) {
		removed = append(removed, args[len(args)-1])
		return nil, nil
	}

	if _, err := BuildImage(context.Background(), "/d", "d", "log"); err == nil {
		t.Fatal("expected build error")
	}
	if len(removed) != 1 {
		t.Fatalf("expected failed build to be cleaned up, got %v", removed)
	}
}

func TestDirectoryContainerDetectsDockerfile(t *testing.T) {
	dir := t.TempDir()
	if DirectoryContainer(dir).Dockerfile != "" {
		t.Fatal("no Dockerfile expected")
	}
	if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if DirectoryContainer(dir).Dockerfile == "" {
		t.Fatal("Dockerfile should be detected")
	}
}
