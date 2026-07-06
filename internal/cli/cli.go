// Package cli implements the envsentinel command-line interface.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/OctopusGarage/envsentinel/internal/checks"
	"github.com/OctopusGarage/envsentinel/internal/config"
	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/report"
)

// Run parses args and dispatches to the appropriate subcommand.
// It returns the process exit code; errors are written to stderr by the caller.
func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp(stdout)
		return 0
	}
	if args[0] == "--version" || args[0] == "-v" {
		fmt.Fprintf(stdout, "envsentinel %s\n", checks.Version)
		return 0
	}

	switch args[0] {
	case "analyse", "analyze":
		return runAnalyse(args[1:], stdout)
	case "fix":
		return runFix(args[1:], stdout)
	case "config":
		return runConfig(args[1:], stdout)
	case "completion":
		return runCompletion(args[1:], stdout)
	case "doctor":
		return runDoctor(stdout)
	case "inspect":
		return runInspect(args[1:], stdout)
	case "rules":
		return runRules(stdout)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\nRun `envsentinel --help` for usage.\n", args[0])
		return 2
	}
}

func printHelp(stdout io.Writer) {
	fmt.Fprint(stdout, `Env Sentinel

Usage:
  envsentinel --version
  envsentinel analyse [--json] [--no-network] [--verbose] [--explain] [--quiet] [--browser] [--browser-dir dir] [--config path]
  envsentinel analyze [--json] [--no-network] [--verbose] [--explain] [--quiet] [--browser] [--browser-dir dir] [--config path]
  envsentinel fix --dry-run [--config path]
  envsentinel config path
  envsentinel config init [--force] [--path path]
  envsentinel config show [--path path]
  envsentinel completion zsh
  envsentinel completion install zsh [--path path] [--zshrc path] [--update-zshrc]
  envsentinel doctor
  envsentinel inspect shell|proxy|network|device|tools|browser|all [--no-network] [--browser-dir dir] [--config path]
  envsentinel rules

Commands:
  analyse     Check local timezone, proxy, shell, tool, Claude config, and network signals
  fix         Preview safe cleanup actions
  config      Manage configuration file
  completion  Print shell completion script
  doctor      Check envsentinel installation, config, cache, and completion
  inspect     Show one focused check group
  rules       Show built-in China signal rules

Options:
  --json        Print machine-readable JSON
  --no-network  Skip exit IP lookup
  --verbose     Show OK checks and full verified details
  --explain     Show rule explanations
  --quiet       Print only clear, review, or high
  --browser     Include browser fingerprint check
  --browser-dir Browser detector directory (default web/browser-detector)
  --config      Config file path (default ~/.config/envsentinel/config.json)
`)
}

func runAnalyse(args []string, stdout io.Writer) int {
	fs := flag.NewFlagSet("analyse", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	jsonOutput := fs.Bool("json", false, "output JSON")
	noNetwork := fs.Bool("no-network", false, "skip network exit check")
	verbose := fs.Bool("verbose", false, "show OK checks and full verified details")
	explain := fs.Bool("explain", false, "show rule explanations")
	quiet := fs.Bool("quiet", false, "print only clear, review, or high")
	browser := fs.Bool("browser", false, "include browser fingerprint check")
	browserDir := fs.String("browser-dir", checks.DefaultBrowserDetectorDir(), "browser detector directory")
	configPath := fs.String("config", config.DefaultPath(), "config file path")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	checks.SetExtraChinaSignalTerms(cfg.ExtraChinaTerms)
	skipNetwork := cfg.DefaultNoNetwork
	if flagWasSet(fs, "no-network") {
		skipNetwork = *noNetwork
	}

	browserDirValue := ""
	if *browser {
		browserDirValue = *browserDir
	}

	rep := checks.BuildReportFromSystemOptions(checks.SystemOptions{
		SkipNetwork:     skipNetwork,
		Endpoint:        cfg.NetworkEndpoint,
		NetworkCacheTTL: cfg.NetworkCacheTTL(),
		BrowserDir:      browserDirValue,
	})

	code := exitCodeForStatus(rep.Overall.Status)
	if *quiet {
		fmt.Fprintln(stdout, quietLabel(rep.Overall.Status))
		return code
	}

	stdoutFile := getStdoutFile(stdout)
	if shouldUseJSONOutput(*jsonOutput, stdoutFile) {
		out, err := report.JSON(rep)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Fprint(stdout, out)
		return code
	}

	fmt.Fprint(stdout, report.Terminal(rep, report.Options{Verbose: *verbose || *explain, Explain: *explain, Color: shouldUseColorOutput(stdoutFile)}))
	return code
}

func flagWasSet(fs *flag.FlagSet, name string) bool {
	wasSet := false
	fs.Visit(func(flag *flag.Flag) {
		if flag.Name == name {
			wasSet = true
		}
	})
	return wasSet
}

func quietLabel(status model.Status) string {
	switch status {
	case model.StatusHigh:
		return "high"
	case model.StatusWarning:
		return "review"
	default:
		return "clear"
	}
}

func exitCodeForStatus(status model.Status) int {
	switch status {
	case model.StatusHigh, model.StatusWarning:
		return 1
	default:
		return 0
	}
}

func shouldUseJSONOutput(forceJSON bool, stdout *os.File) bool {
	if forceJSON {
		return true
	}
	if stdout == nil {
		return false
	}
	info, err := stdout.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) == 0
}

func shouldUseColorOutput(stdout *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if stdout == nil {
		return false
	}
	info, err := stdout.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func getStdoutFile(stdout io.Writer) *os.File {
	if f, ok := stdout.(*os.File); ok {
		return f
	}
	return nil
}
