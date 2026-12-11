package sonarqube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

var ProcessingPollInterval = 3 * time.Second

var processingTaskURL = regexp.MustCompile(`api/ce/task\?id=([A-Za-z0-9-]+)`)

// ReadProcessingTaskID returns the processing task id from the scanner log. The scanner
// prints the task URL on success; the report-task.txt file is not reliably present
// in the project directory.
func ReadProcessingTaskID(logPath string) (string, error) {
	data, err := os.ReadFile(logPath)
	if err != nil {
		return "", fmt.Errorf("scanner log not readable: %w", err)
	}
	m := processingTaskURL.FindSubmatch(data)
	if m == nil {
		return "", fmt.Errorf("analysis task id not found in scanner log %s", logPath)
	}
	return string(m[1]), nil
}

type ProcessingTask struct {
	Status       string `json:"status"`
	AnalysisID   string `json:"analysisId"`
	ErrorMessage string `json:"errorMessage"`
}

func fetchProcessingTask(ctx context.Context, hostURL, token, taskID string) (ProcessingTask, error) {
	q := url.Values{}
	q.Set("id", taskID)

	body, err := sonarGet(ctx, strings.TrimRight(hostURL, "/")+"/api/ce/task?"+q.Encode(), token)
	if err != nil {
		return ProcessingTask{}, err
	}

	var resp struct {
		Task ProcessingTask `json:"task"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return ProcessingTask{}, err
	}
	return resp.Task, nil
}

// WaitForProcessingTask polls the server until it finishes processing the analysis report.
// onStatus is called each time the task status changes. The context bounds the wait.
func WaitForProcessingTask(ctx context.Context, hostURL, token, taskID string, onStatus func(status string)) (ProcessingTask, error) {
	last := ""
	for {
		task, err := fetchProcessingTask(ctx, hostURL, token, taskID)
		if err != nil {
			return ProcessingTask{}, err
		}

		if task.Status != last {
			last = task.Status
			onStatus(task.Status)
		}

		switch task.Status {
		case "SUCCESS":
			return task, nil
		case "FAILED", "CANCELED":
			if task.ErrorMessage != "" {
				return ProcessingTask{}, fmt.Errorf("SonarQube analysis task %s: %s", task.Status, task.ErrorMessage)
			}
			return ProcessingTask{}, fmt.Errorf("SonarQube analysis task %s", task.Status)
		}

		select {
		case <-ctx.Done():
			return ProcessingTask{}, ctx.Err()
		case <-time.After(ProcessingPollInterval):
		}
	}
}

// ScannerArgs builds the docker run arguments. The token is not passed to the
// container: the scanner reads sonar.host.url and sonar.token from the mounted
