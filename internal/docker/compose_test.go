package docker

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindComposeFile(t *testing.T) {
	dir := t.TempDir()

	if _, err := FindComposeFile(dir); err == nil {
		t.Fatal("expected an error when no compose file exists")
	}

	if err := os.WriteFile(filepath.Join(dir, "docker-compose.yml"), []byte("services: {}"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := FindComposeFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "docker-compose.yml" {
		t.Fatalf("expected docker-compose.yml, got %s", got)
	}

	if err := os.WriteFile(filepath.Join(dir, "compose.yaml"), []byte("services: {}"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err = FindComposeFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "compose.yaml" {
		t.Fatalf("expected compose.yaml to take precedence, got %s", got)
	}
}

func TestParseComposeServices(t *testing.T) {
	data := []byte(`
services:
  web:
    image: nginx
    container_name: my-web
    ports:
      - "8080:80"
  db:
    image: postgres
    ports:
      - target: 5432
        published: "5432"
  cache:
    image: redis
  worker:
    image: worker
    expose:
      - "9000"
  empty:
    image: empty
    ports: []
`)

	services, err := ParseComposeServices(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 5 {
		t.Fatalf("expected 5 services, got %d", len(services))
	}

	want := []ComposeService{
		{Name: "web", ContainerName: "my-web", HasPorts: true},
		{Name: "db", HasPorts: true},
		{Name: "cache"},
		{Name: "worker"},
		{Name: "empty"},
	}
	for i, w := range want {
		if services[i] != w {
			t.Errorf("service %d: expected %+v, got %+v", i, w, services[i])
		}
	}
}

func TestComposeServicesWithPorts(t *testing.T) {
	services := []ComposeService{
		{Name: "web", HasPorts: true},
		{Name: "worker"},
		{Name: "db", HasPorts: true},
		{Name: "cache"},
	}

	got := ComposeServicesWithPorts(services)
	if len(got) != 2 || got[0].Name != "web" || got[1].Name != "db" {
		t.Fatalf("expected [web db] in order, got %+v", got)
	}
}

func TestParseComposeServicesInvalidYAML(t *testing.T) {
	if _, err := ParseComposeServices([]byte("services: [")); err == nil {
		t.Fatal("expected an error for invalid YAML")
	}
}

func TestParseComposeServicesWithoutServices(t *testing.T) {
	services, err := ParseComposeServices([]byte("version: \"3\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 0 {
		t.Fatalf("expected no services, got %+v", services)
	}
}

func TestFindComposeContainerByContainerName(t *testing.T) {
	containers := []Container{
		{Name: "other", ComposeService: "db"},
		{Name: "my-web", ComposeService: "web"},
	}

	got, ok := FindComposeContainer(ComposeService{Name: "web", ContainerName: "my-web"}, containers, "/project")
	if !ok || got.Name != "my-web" {
		t.Fatalf("expected my-web, got %+v (ok=%v)", got, ok)
	}
}

func TestFindComposeContainerByServiceLabel(t *testing.T) {
	containers := []Container{
		{Name: "project-db-1", ComposeService: "db", ComposeWorkingDir: "/project"},
		{Name: "other-db-1", ComposeService: "db", ComposeWorkingDir: "/other"},
	}

	got, ok := FindComposeContainer(ComposeService{Name: "db"}, containers, "/project")
	if !ok || got.Name != "project-db-1" {
		t.Fatalf("expected project-db-1, got %+v (ok=%v)", got, ok)
	}

	if _, ok := FindComposeContainer(ComposeService{Name: "db"}, containers, "/missing"); ok {
		t.Fatal("expected no match for a different project directory")
	}
}

func TestFindComposeContainerWithoutWorkingDirLabel(t *testing.T) {
	containers := []Container{
		{Name: "project-db-1", ComposeService: "db"},
	}

	got, ok := FindComposeContainer(ComposeService{Name: "db"}, containers, "/project")
	if !ok || got.Name != "project-db-1" {
		t.Fatalf("expected project-db-1, got %+v (ok=%v)", got, ok)
	}
}
