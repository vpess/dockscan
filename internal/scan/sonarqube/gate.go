package sonarqube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

func FetchQualityGateStatus(ctx context.Context, hostURL, token, analysisID string) (string, error) {
	q := url.Values{}
	q.Set("analysisId", analysisID)

	body, err := sonarGet(ctx, strings.TrimRight(hostURL, "/")+"/api/qualitygates/project_status?"+q.Encode(), token)
	if err != nil {
		return "", err
	}

	var resp struct {
		ProjectStatus struct {
			Status string `json:"status"`
		} `json:"projectStatus"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", err
	}
	return resp.ProjectStatus.Status, nil
}

// QualityGateFailed interprets the quality gate status of the analysis.
func QualityGateFailed(status string) (bool, error) {
	switch status {
	case "ERROR":
		return true, nil
	case "OK", "WARN":
		return false, nil
	default:
		return false, fmt.Errorf("quality gate status unavailable (status %q)", status)
	}
}
