package cli

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/OctopusGarage/envsentinel/internal/checks"
	"github.com/OctopusGarage/envsentinel/internal/config"
	"github.com/OctopusGarage/envsentinel/internal/fix"
)

func runFix(args []string, stdout io.Writer) int {
	fs := flag.NewFlagSet("fix", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dryRun := fs.Bool("dry-run", false, "preview fix actions without changing files")
	configPath := fs.String("config", config.DefaultPath(), "config file path")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if !*dryRun {
		fmt.Fprintln(os.Stderr, "fix currently supports --dry-run only")
		return 2
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	checks.SetExtraChinaSignalTerms(cfg.ExtraChinaTerms)
	rep := checks.BuildReportFromSystemOptions(checks.SystemOptions{
		SkipNetwork:     cfg.DefaultNoNetwork,
		Endpoint:        cfg.NetworkEndpoint,
		NetworkCacheTTL: cfg.NetworkCacheTTL(),
	})
	fmt.Fprint(stdout, fix.RenderDryRun(fix.Plan(rep)))
	return 0
}
