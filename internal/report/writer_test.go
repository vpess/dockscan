package report

import (
	"os"
	"sync"
	"testing"
)

func TestNewReportFileUniqueness(t *testing.T) {
	t.Cleanup(func() { os.RemoveAll("dockscan-reports") })

	const n = 200
	names := make([]string, n)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			name, err := NewReportFile("trivy-report-app")
			if err != nil {
				t.Errorf("NewReportFile returned error: %v", err)
				return
			}
			names[i] = name
		}(i)
	}
	wg.Wait()

	seen := make(map[string]bool, n)
	for _, name := range names {
		if name == "" {
			continue
		}
		if seen[name] {
			t.Fatalf("duplicate report file name: %s", name)
		}
		seen[name] = true
	}

	if len(seen) != n {
		t.Fatalf("expected %d unique names, got %d", n, len(seen))
	}
}
