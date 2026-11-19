package docker

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirectoryContainerUsesDirectoryName(t *testing.T) {
	c := DirectoryContainer("/home/u/My Project")
	if c.Name != "My-Project" || c.SourceDir != "/home/u/My Project" || !c.Standalone() {
		t.Fatalf("unexpected container: %+v", c)
	}
}

func TestGetContainerSourceDirSkipsDockerForDirectory(t *testing.T) {
	dir := t.TempDir()
	got, err := GetContainerSourceDir(DirectoryContainer(dir))
	if err != nil || got != dir {
		t.Fatalf("expected %s, got %q (%v)", dir, got, err)
	}
}

func TestHasSonarProperties(t *testing.T) {
	dir := t.TempDir()
	if HasSonarProperties(dir) {
		t.Fatal("no properties file yet")
	}
	if err := os.WriteFile(filepath.Join(dir, "sonar-project.properties"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if !HasSonarProperties(dir) {
		t.Fatal("properties file should be detected")
	}
}
