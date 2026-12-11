package sonarqube

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const sonarIssuesTimeout = 30 * time.Second

func sonarGet(ctx context.Context, rawURL, token string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(token, "")

	resp, err := (&http.Client{Timeout: sonarIssuesTimeout}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response status: %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}
