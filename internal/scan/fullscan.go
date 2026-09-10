package scan

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/ui"
	"fmt"
	"os"
)

func RunFullScan(ctx context.Context, container docker.Container, prog ui.ProgressManager) error {
	if err := RunSonar(ctx, container, prog); err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  %v (continuing)\n", err)
	}
	if err := RunTrivy(ctx, container, prog); err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  %v (continuing)\n", err)
	}
	if err := RunZap(ctx, container, prog); err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  %v (continuing)\n", err)
	}
	return nil
}
