package docker

import (
	"fmt"
	"testing"
)

type fakeExit int

func (f fakeExit) Error() string { return fmt.Sprintf("exit status %d", int(f)) }
func (f fakeExit) ExitCode() int { return int(f) }

func TestContainerInfoWithComposeLabels(t *testing.T) {
	got := ContainerInfo("my-web|0.0.0.0:8080->80/tcp|nginx:latest|web|/home/user/project")

	if got.Name != "my-web" || got.Port != "8080" || got.Image != "nginx:latest" {
		t.Fatalf("unexpected container fields: %+v", got)
	}
	if got.ComposeService != "web" || got.ComposeWorkingDir != "/home/user/project" {
		t.Fatalf("unexpected compose labels: %+v", got)
	}

	legacy := ContainerInfo("legacy|0.0.0.0:3000->3000/tcp|app:latest")
	if legacy.ComposeService != "" || legacy.ComposeWorkingDir != "" {
		t.Fatalf("expected empty compose labels, got %+v", legacy)
	}
}

func TestExitCode(t *testing.T) {
	code, ok := ExitCode(fmt.Errorf("docker run failed: %w", fakeExit(3)))
	if !ok || code != 3 {
		t.Fatalf("expected wrapped exit code 3, got %d (ok=%v)", code, ok)
	}

	if _, ok := ExitCode(fmt.Errorf("plain error")); ok {
		t.Fatal("expected no exit code for plain error")
	}
}

func TestContainerInfoState(t *testing.T) {
	if c := ContainerInfo("a||img|s|/d|exited"); c.Running {
		t.Fatalf("exited container must not be running: %+v", c)
	}
	if c := ContainerInfo("a||img|s|/d|running"); !c.Running {
		t.Fatalf("running container expected: %+v", c)
	}
	if c := ContainerInfo("a||img"); !c.Running {
		t.Fatalf("lines without state are running containers: %+v", c)
	}
}
