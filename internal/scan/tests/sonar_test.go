package tests

import (
	"context"
	"dockscan/internal/scan/sonarqube"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSonarIssuesURL(t *testing.T) {
	got := sonarqube.IssuesURL("https://sonar.example.com/", "my-proj", 2)
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "sonar.example.com" || u.Path != "/api/issues/search" {
		t.Fatalf("unexpected url: %s", got)
	}
	want := map[string]string{
		"components":       "my-proj",
		"issueStatuses":    "OPEN,CONFIRMED",
		"ps":               "500",
		"p":                "2",
		"additionalFields": "rules",
	}
	for k, v := range want {
		if u.Query().Get(k) != v {
			t.Errorf("%s: expected %q, got %q", k, v, u.Query().Get(k))
		}
	}
	for _, k := range []string{"branch", "impactSoftwareQualities"} {
		if u.Query().Has(k) {
			t.Errorf("%s must not filter the report", k)
		}
	}
}

func TestSonarQualityGateFailed(t *testing.T) {
	cases := []struct {
		status     string
		wantFailed bool
		wantErr    bool
	}{
		{"OK", false, false},
		{"WARN", false, false},
		{"ERROR", true, false},
		{"NONE", false, true},
		{"", false, true},
	}

	for _, tc := range cases {
		failed, err := sonarqube.QualityGateFailed(tc.status)
		if failed != tc.wantFailed || (err != nil) != tc.wantErr {
			t.Errorf("status %q: got failed=%v err=%v", tc.status, failed, err)
		}
	}
}

func TestReadProcessingTaskID(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "scanner.log")

	if _, err := sonarqube.ReadProcessingTaskID(logPath); err == nil {
		t.Fatal("expected error when the log is missing")
	}

	log := "19:14:15.237 INFO  More about the report processing at https://analysis-code.indrabrasil.com.br/api/ce/task?id=5f4d18ef-f8d7-4d02-b170-8b283793c0e9\n"
	if err := os.WriteFile(logPath, []byte(log), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := sonarqube.ReadProcessingTaskID(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != "5f4d18ef-f8d7-4d02-b170-8b283793c0e9" {
		t.Fatalf("unexpected task id %q", got)
	}

	if err := os.WriteFile(logPath, []byte("no task here\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := sonarqube.ReadProcessingTaskID(logPath); err == nil {
		t.Fatal("expected error when the log has no task url")
	}
}

func TestWaitForProcessingTaskPollsUntilSuccess(t *testing.T) {
	defer func(d time.Duration) { sonarqube.ProcessingPollInterval = d }(sonarqube.ProcessingPollInterval)
	sonarqube.ProcessingPollInterval = time.Millisecond

	statuses := []string{"PENDING", "IN_PROGRESS", "IN_PROGRESS", "SUCCESS"}
	calls := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "task-123" {
			t.Errorf("unexpected task id %q", r.URL.Query().Get("id"))
		}
		status := statuses[calls]
		if calls < len(statuses)-1 {
			calls++
		}
		fmt.Fprintf(w, `{"task":{"status":%q,"analysisId":"an-1"}}`, status)
	}))
	defer server.Close()

	var seen []string
	task, err := sonarqube.WaitForProcessingTask(context.Background(), server.URL, "tok", "task-123", func(s string) {
		seen = append(seen, s)
	})
	if err != nil {
		t.Fatal(err)
	}
	if task.AnalysisID != "an-1" {
		t.Fatalf("expected analysis an-1, got %q", task.AnalysisID)
	}
	if strings.Join(seen, ",") != "PENDING,IN_PROGRESS,SUCCESS" {
		t.Fatalf("expected status changes only, got %v", seen)
	}
}

func TestWaitForProcessingTaskFailedTask(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"task":{"status":"FAILED","errorMessage":"parse error"}}`)
	}))
	defer server.Close()

	_, err := sonarqube.WaitForProcessingTask(context.Background(), server.URL, "tok", "task-123", func(string) {})
	if err == nil || !strings.Contains(err.Error(), "FAILED: parse error") {
		t.Fatalf("expected FAILED error with message, got %v", err)
	}
}

func TestWaitForProcessingTaskStopsWhenContextEnds(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"task":{"status":"IN_PROGRESS"}}`)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := sonarqube.WaitForProcessingTask(ctx, server.URL, "tok", "task-123", func(string) {})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline error, got %v", err)
	}
}

func TestSonarScannerArgsHaveNoToken(t *testing.T) {
	props := map[string]string{
		"sonar.token":      "secret-token",
		"sonar.projectKey": "my-proj",
		"sonar.host.url":   "https://sonar.example.com",
	}

	args := sonarqube.ScannerArgs("dockscan-sonar-x-1", "/src", props)
	joined := strings.Join(args, " ")

	if strings.Contains(joined, "secret-token") || strings.Contains(joined, "sonar.token") {
		t.Fatalf("token must not appear in docker args: %s", joined)
	}
	if strings.Contains(joined, "-e ") {
		t.Fatalf("no environment variables may be passed to the container: %s", joined)
	}
	if !strings.Contains(joined, "--name dockscan-sonar-x-1") {
		t.Fatalf("expected named container: %s", joined)
	}
	if !strings.Contains(joined, "-Dsonar.projectKey=my-proj") {
		t.Fatalf("expected project key property: %s", joined)
	}
}

func TestCollectSonarIssuesPaginates(t *testing.T) {
	const total = 501
	var requests []url.Values

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		requests = append(requests, q)
		if user, _, _ := r.BasicAuth(); user != "tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		page := 1
		fmt.Sscanf(q.Get("p"), "%d", &page)
		start := (page - 1) * 500
		end := start + 500
		if end > total {
			end = total
		}

		var issues []string
		for i := start; i < end; i++ {
			issues = append(issues, fmt.Sprintf(`{"key":"i%d","rule":"r%d"}`, i, i%2))
		}
		fmt.Fprintf(w, `{"paging":{"total":%d},"components":[{"key":"my-proj"}],`+
			`"rules":[{"key":"r0"},{"key":"r1"}],"issues":[%s]}`,
			total, strings.Join(issues, ","))
	}))
	defer server.Close()

	body, err := sonarqube.CollectIssues(context.Background(), server.URL, "tok", "my-proj")
	if err != nil {
		t.Fatal(err)
	}

	var out struct {
		Paging struct {
			Total int `json:"total"`
		} `json:"paging"`
		Rules  []struct{ Key string } `json:"rules"`
		Issues []json.RawMessage      `json:"issues"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}

	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(requests))
	}
	if len(out.Issues) != total {
		t.Fatalf("expected %d issues, got %d", total, len(out.Issues))
	}
	if len(out.Rules) != 2 {
		t.Fatalf("expected rules merged by key, got %d", len(out.Rules))
	}
	if out.Paging.Total != total {
		t.Fatalf("expected total %d, got %d", total, out.Paging.Total)
	}
}

func TestFetchQualityGateStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/qualitygates/project_status" || r.URL.Query().Get("analysisId") != "an-1" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, `{"projectStatus":{"status":"ERROR"}}`)
	}))
	defer server.Close()

	status, err := sonarqube.FetchQualityGateStatus(context.Background(), server.URL, "tok", "an-1")
	if err != nil {
		t.Fatal(err)
	}
	if status != "ERROR" {
		t.Fatalf("expected ERROR, got %q", status)
	}
}
