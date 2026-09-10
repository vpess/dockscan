package cmd

import (
	"context"
	"dockscan/internal/docker"
	"dockscan/internal/ui"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

var (
	containerFlag string
	scanFlag      string
	quietFlag     bool
	parallelFlag  bool
)

func init() {
	flag.StringVar(&containerFlag, "container", "", "Image name of the container to scan (e.g., 'nginx:latest')")
	flag.StringVar(&containerFlag, "c", "", "Short for --container")

	flag.StringVar(&scanFlag, "scan", "", "Scan type(s), comma-separated (sonar, trivy, zap, full)")
	flag.StringVar(&scanFlag, "s", "", "Short for --scan")

	flag.BoolVar(&quietFlag, "quiet", false, "Run in quiet mode (no output)")
	flag.BoolVar(&quietFlag, "q", false, "Short for --quiet")

	flag.BoolVar(&parallelFlag, "parallel", false, "Run multiple scans concurrently")
	flag.BoolVar(&parallelFlag, "p", false, "Short for --parallel")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "🐋 Dockscan - Container Security Scanner\n\n")

		fmt.Fprintf(os.Stderr, "USAGE:\n")
		fmt.Fprintf(os.Stderr, "  dockscan [flags]\n\n")

		fmt.Fprintf(os.Stderr, "OPTIONS:\n")
		fmt.Fprintf(os.Stderr, "  -c, --container string   Image of the targeted container (e.g., 'nginx:latest')\n")
		fmt.Fprintf(os.Stderr, "  -s, --scan string        Scan type(s), comma-separated (sonar, trivy, zap, full)\n")
		fmt.Fprintf(os.Stderr, "  -p, --parallel           Run multiple scans concurrently\n")
		fmt.Fprintf(os.Stderr, "  -q, --quiet              Run in quiet mode (no output)\n")
		fmt.Fprintf(os.Stderr, "  -h, --help               Show this help message\n\n")

		fmt.Fprintf(os.Stderr, "AVAILABLE SCANS:\n")
		fmt.Fprintf(os.Stderr, "  sonar      Static code analysis using SonarQube\n")
		fmt.Fprintf(os.Stderr, "  trivy      Vulnerability scan (Static Analysis) using Trivy\n")
		fmt.Fprintf(os.Stderr, "  zap        Web application security scan (DAST) using OWASP ZAP\n")
		fmt.Fprintf(os.Stderr, "  full       Run all available scans sequentially\n\n")

		fmt.Fprintf(os.Stderr, "EXAMPLES:\n")
		fmt.Fprintf(os.Stderr, "  $ dockscan -c my_project -s trivy      # CLI modeflags\n")
		fmt.Fprintf(os.Stderr, "  $ dockscan -c my_project -s trivy,zap  # Multiple scans\n")
		fmt.Fprintf(os.Stderr, "  $ dockscan -c my_project -s full -p    # All scans in parallel\n")
		fmt.Fprintf(os.Stderr, "  $ dockscan                             # Interactive mode (menu)\n\n")

		fmt.Fprintf(os.Stderr, "LEARN MORE:\n")
		fmt.Fprintf(os.Stderr, "  Full documentation and source code available at:\n")
		fmt.Fprintf(os.Stderr, "  https://github.com/vpess/dockscan\n\n")
	}
}

func isFlagSet(names ...string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) {
		for _, n := range names {
			if f.Name == n {
				set = true
			}
		}
	})
	return set
}

func Root() {
	flag.Parse()

	ui.ClearTerminal()

	if !quietFlag {
		fmt.Println("🐋 Welcome to dockscan!")
	}

	container := selectContainer()

	actions, isInteractive := selectScans()

	wantParallel := parallelFlag
	if len(actions) > 1 && !quietFlag && isInteractive && !isFlagSet("parallel", "p") {
		choice, _ := ui.SelectMenu("⚡ Como executar os scans?", []string{"🚀 Em paralelo", "🐢 Sequencial"})
		wantParallel = choice == 0
	}

	actions = expandFullScanIfNeeded(actions, wantParallel)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if wantParallel && len(actions) > 1 {
		runScansConcurrent(ctx, container, actions)
	} else {
		runScansSequential(ctx, container, actions)
	}
}

func runScansSequential(ctx context.Context, container docker.Container, actions []Action) {
	var progress ui.ProgressManager

	if quietFlag {
		progress = &ui.QuietProgress{}
	} else {
		progress = ui.NewSpinnerProgress()
	}

	for _, action := range actions {
		if !action.IsQuiet && !quietFlag {
			fmt.Printf("%s on %s\n", action.Label, container.Name)
		}

		if err := action.Run(ctx, container, progress); err != nil && quietFlag {
			fmt.Fprintf(os.Stderr, "\n%s\n", err)
		}
	}
}

type scanResult struct {
	label string
	err   error
}

func runScansConcurrent(ctx context.Context, container docker.Container, actions []Action) {
	if !quietFlag {
		for _, action := range actions {
			if !action.IsQuiet {
				fmt.Printf("%s on %s\n", action.Label, container.Name)
			}
		}
	}

	ms := ui.NewMultiSpinner(labelsFrom(actions), quietFlag)
	ms.Start()

	var wg sync.WaitGroup
	results := make([]scanResult, len(actions))

	for i, action := range actions {
		wg.Add(1)
		go func(idx int, act Action) {
			defer wg.Done()

			err := act.Run(ctx, container, ui.NewIndexedProgress(ms, idx))
			results[idx] = scanResult{label: act.Label, err: err}
		}(i, action)
	}

	wg.Wait()
	ms.Stop()

	if quietFlag {
		for _, result := range results {
			if result.err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", result.label, result.err)
			}
		}
		return
	}

	printSummary(results)
}

func labelsFrom(actions []Action) []string {
	labels := make([]string, len(actions))
	for i, action := range actions {
		labels[i] = action.Label
	}
	return labels
}

func printSummary(results []scanResult) {
	if quietFlag {
		return
	}

	fmt.Println("\nScan summary:")

	for _, result := range results {
		if result.err != nil {
			fmt.Printf(" ✖ %s: %v\n", result.label, result.err)
			continue
		}
		fmt.Printf(" ✔ %s\n", result.label)
	}
}
