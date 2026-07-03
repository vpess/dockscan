package cmd

import (
	"dockscan/internal/ui"
	"flag"
	"fmt"
	"os"
)

var (
	containerFlag string
	scanFlag      string
	quietFlag     bool
)

func init() {
	flag.StringVar(&containerFlag, "container", "", "Image name of the container to scan (e.g., 'nginx:latest')")
	flag.StringVar(&containerFlag, "c", "", "Short for --container")

	flag.StringVar(&scanFlag, "scan", "", "Scan type (Trivy, Zap, Full)")
	flag.StringVar(&scanFlag, "s", "", "Short for --scan")

	flag.BoolVar(&quietFlag, "quiet", false, "Run in quiet mode (no output)")
	flag.BoolVar(&quietFlag, "q", false, "Short for --quiet")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "🐋 Dockscan - Container Security Scanner\n\n")

		fmt.Fprintf(os.Stderr, "USAGE:\n")
		fmt.Fprintf(os.Stderr, "  dockscan [flags]\n\n")

		fmt.Fprintf(os.Stderr, "OPTIONS:\n")
		fmt.Fprintf(os.Stderr, "  -c, --container string   Image of the targeted container (e.g., 'nginx:latest')\n")
		fmt.Fprintf(os.Stderr, "  -s, --scan string        Scan type (trivy, zap, full)\n")
		fmt.Fprintf(os.Stderr, "  -q, --quiet              Run in quiet mode (no output)\n")
		fmt.Fprintf(os.Stderr, "  -h, --help               Show this help message\n\n")

		fmt.Fprintf(os.Stderr, "AVAILABLE SCANS:\n")
		fmt.Fprintf(os.Stderr, "  trivy      Vulnerability scan (Static Analysis) using Trivy\n")
		fmt.Fprintf(os.Stderr, "  zap        Web application security scan (DAST) using OWASP ZAP\n")
		fmt.Fprintf(os.Stderr, "  full       Run all available scans sequentially\n\n")

		fmt.Fprintf(os.Stderr, "EXAMPLES:\n")
		fmt.Fprintf(os.Stderr, "  $ dockscan -c my_project -s trivy      # CLI modeflags\n")
		fmt.Fprintf(os.Stderr, "  $ dockscan                             # Interactive mode (menu)\n\n")

		fmt.Fprintf(os.Stderr, "LEARN MORE:\n")
		fmt.Fprintf(os.Stderr, "  Full documentation and source code available at:\n")
		fmt.Fprintf(os.Stderr, "  https://github.com/vpess/dockscan\n\n")
	}
}

func Root() {
	flag.Parse()

	ui.ClearTerminal()

	if !quietFlag {
		fmt.Println("🐋 Welcome to dockscan!")
	}

	var progress ui.ProgressManager

	if quietFlag {
		progress = &ui.QuietProgress{}
	} else {
		progress = ui.NewSpinnerProgress()
	}

	container := selectContainer()

	selectedAction := selectScan()
	if !selectedAction.IsQuiet && !quietFlag {
		fmt.Printf("%s on %s\n", selectedAction.Label, container.Name)
	}

	if err := selectedAction.Run(container, progress); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %s on '%s' failed:\n  %v\n", selectedAction.Label, container.Name, err)
		return
	}

	if !quietFlag {
		fmt.Println("✅ Scan completed successfully!")
	}
}
