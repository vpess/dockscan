package sonarqube

import (
	"context"
	"dockscan/internal/report"
	"encoding/json"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const sonarIssuesPageSize = 500

// IssuesURL builds the same search the SonarQube UI uses for open issues:
// no quality or branch filter, so the report matches the issues page.
func IssuesURL(hostURL, projectKey string, page int) string {
	q := url.Values{}
	q.Set("components", projectKey)
	q.Set("issueStatuses", "OPEN,CONFIRMED")
	q.Set("ps", strconv.Itoa(sonarIssuesPageSize))
	q.Set("p", strconv.Itoa(page))
	q.Set("additionalFields", "rules")

	return strings.TrimRight(hostURL, "/") + "/api/issues/search?" + q.Encode()
}

type sonarIssuesPage struct {
	Paging struct {
		Total int `json:"total"`
	} `json:"paging"`
	Components []json.RawMessage `json:"components,omitempty"`
	Rules      []json.RawMessage `json:"rules,omitempty"`
	Issues     []json.RawMessage `json:"issues"`
}

// CollectIssues reads every page of the issues search and merges them into
// one document. The API returns at most sonarIssuesPageSize issues per request.
func CollectIssues(ctx context.Context, hostURL, token, projectKey string) ([]byte, error) {
	merged := sonarIssuesPage{Issues: []json.RawMessage{}}
	seenRules := make(map[string]bool)

	for page := 1; ; page++ {
		body, err := sonarGet(ctx, IssuesURL(hostURL, projectKey, page), token)
		if err != nil {
			return nil, err
		}

		var p sonarIssuesPage
		if err := json.Unmarshal(body, &p); err != nil {
			return nil, err
		}

		if page == 1 {
			merged.Components = p.Components
		}
		merged.Paging.Total = p.Paging.Total
		merged.Issues = append(merged.Issues, p.Issues...)

		// Each page only lists the rules of its own issues, so rules are merged by key.
		for _, rule := range p.Rules {
			var key struct {
				Key string `json:"key"`
			}
			if err := json.Unmarshal(rule, &key); err != nil {
				return nil, err
			}
			if !seenRules[key.Key] {
				seenRules[key.Key] = true
				merged.Rules = append(merged.Rules, rule)
			}
		}

		if len(p.Issues) == 0 || len(merged.Issues) >= p.Paging.Total {
			break
		}
	}

	return json.MarshalIndent(merged, "", "  ")
}

func FetchIssues(ctx context.Context, hostURL, token, projectKey, containerName string) (string, error) {
	body, err := CollectIssues(ctx, hostURL, token, projectKey)
	if err != nil {
		return "", err
	}

	reportFile, err := report.NewReportFileExt("sonar-issues-"+containerName, "json")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(reportFile, body, 0644); err != nil {
		return "", err
	}
	return reportFile, nil
}
