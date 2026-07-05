package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/OctopusGarage/envsentinel/internal/checks"
	"github.com/OctopusGarage/envsentinel/internal/config"
	"github.com/OctopusGarage/envsentinel/internal/fix"
	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/report"
)

func main() {
	code, err := run(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(code)
}

func run(args []string, stdout *os.File) (int, error) {
	return runWithOutput(args, stdout, stdout)
}

func runWithWriter(args []string, stdout io.Writer) (int, error) {
	return runWithOutput(args, stdout, nil)
}

func runWithOutput(args []string, stdout io.Writer, stdoutFile *os.File) (int, error) {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp(stdout)
		return 0, nil
	}
	if args[0] == "--version" || args[0] == "-v" {
		fmt.Fprintf(stdout, "envsentinel %s\n", checks.Version)
		return 0, nil
	}

	switch args[0] {
	case "analyse", "analyze":
		return runAnalyse(args[1:], stdout, stdoutFile)
	case "fix":
		return runFix(args[1:], stdout)
	case "config":
		return runConfig(args[1:], stdout)
	case "completion":
		return runCompletion(args[1:], stdout)
	case "doctor":
		return runDoctor(stdout), nil
	case "inspect":
		return runInspect(args[1:], stdout)
	case "rules":
		return runRules(stdout), nil
	default:
		return 2, fmt.Errorf("unknown command %q\n\nRun `envsentinel --help` for usage.", args[0])
	}
}

func runAnalyse(args []string, stdout io.Writer, stdoutFile *os.File) (int, error) {
	fs := flag.NewFlagSet("analyse", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	jsonOutput := fs.Bool("json", false, "output JSON")
	noNetwork := fs.Bool("no-network", false, "skip network exit check")
	verbose := fs.Bool("verbose", false, "show OK checks and full verified details")
	explain := fs.Bool("explain", false, "show rule explanations")
	quiet := fs.Bool("quiet", false, "print only clear, review, or high")
	configPath := fs.String("config", config.DefaultPath(), "config file path")
	if err := fs.Parse(args); err != nil {
		return 2, err
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return 2, err
	}
	checks.SetExtraChinaSignalTerms(cfg.ExtraChinaTerms)
	skipNetwork := cfg.DefaultNoNetwork
	if flagWasSet(fs, "no-network") {
		skipNetwork = *noNetwork
	}

	start := time.Now()
	rep := checks.BuildReportFromSystemOptions(checks.SystemOptions{
		SkipNetwork:     skipNetwork,
		Endpoint:        cfg.NetworkEndpoint,
		NetworkCacheTTL: cfg.NetworkCacheTTL(),
	})
	rep.DurationMS = time.Since(start).Milliseconds()
	code := exitCodeForStatus(rep.Overall.Status)
	if *quiet {
		fmt.Fprintln(stdout, quietLabel(rep.Overall.Status))
		return code, nil
	}
	if shouldUseJSONOutput(*jsonOutput, stdoutFile) {
		out, err := report.JSON(rep)
		if err != nil {
			return 2, err
		}
		fmt.Fprint(stdout, out)
		return code, nil
	}

	fmt.Fprint(stdout, report.Terminal(rep, report.Options{Verbose: *verbose || *explain, Explain: *explain, Color: shouldUseColorOutput(stdoutFile)}))
	return code, nil
}

func runFix(args []string, stdout io.Writer) (int, error) {
	fs := flag.NewFlagSet("fix", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dryRun := fs.Bool("dry-run", false, "preview fix actions without changing files")
	configPath := fs.String("config", config.DefaultPath(), "config file path")
	if err := fs.Parse(args); err != nil {
		return 2, err
	}
	if !*dryRun {
		return 2, fmt.Errorf("fix currently supports --dry-run only")
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return 2, err
	}
	checks.SetExtraChinaSignalTerms(cfg.ExtraChinaTerms)
	rep := checks.BuildReportFromSystemOptions(checks.SystemOptions{
		SkipNetwork:     cfg.DefaultNoNetwork,
		Endpoint:        cfg.NetworkEndpoint,
		NetworkCacheTTL: cfg.NetworkCacheTTL(),
	})
	fmt.Fprint(stdout, fix.RenderDryRun(fix.Plan(rep)))
	return 0, nil
}

func runInspect(args []string, stdout io.Writer) (int, error) {
	if len(args) == 0 {
		return 2, fmt.Errorf("inspect requires shell, proxy, network, device, tools, or all")
	}
	section := args[0]
	fs := flag.NewFlagSet("inspect "+section, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	noNetwork := fs.Bool("no-network", false, "skip network exit check")
	configPath := fs.String("config", config.DefaultPath(), "config file path")
	if err := fs.Parse(args[1:]); err != nil {
		return 2, err
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return 2, err
	}
	checks.SetExtraChinaSignalTerms(cfg.ExtraChinaTerms)
	skipNetwork := cfg.DefaultNoNetwork
	if flagWasSet(fs, "no-network") {
		skipNetwork = *noNetwork
	}
	rep := checks.BuildReportFromSystemOptions(checks.SystemOptions{
		SkipNetwork:     skipNetwork,
		Endpoint:        cfg.NetworkEndpoint,
		NetworkCacheTTL: cfg.NetworkCacheTTL(),
	})
	out, err := renderInspect(rep, section)
	if err != nil {
		return 2, err
	}
	fmt.Fprint(stdout, out)
	return exitCodeForStatus(inspectStatusForSection(rep, section)), nil
}

func runConfig(args []string, stdout io.Writer) (int, error) {
	if len(args) == 0 {
		return 2, fmt.Errorf("config requires path, init, or show")
	}
	switch args[0] {
	case "path":
		fmt.Fprintln(stdout, config.DefaultPath())
		return 0, nil
	case "init":
		fs := flag.NewFlagSet("config init", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		path := fs.String("path", config.DefaultPath(), "config file path")
		force := fs.Bool("force", false, "overwrite existing config")
		if err := fs.Parse(args[1:]); err != nil {
			return 2, err
		}
		if err := config.Init(*path, *force); err != nil {
			return 2, err
		}
		fmt.Fprintf(stdout, "Created %s\n", *path)
		return 0, nil
	case "show":
		fs := flag.NewFlagSet("config show", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		path := fs.String("path", config.DefaultPath(), "config file path")
		if err := fs.Parse(args[1:]); err != nil {
			return 2, err
		}
		data, err := os.ReadFile(*path)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Fprint(stdout, config.ExampleJSON())
				return 0, nil
			}
			return 2, err
		}
		fmt.Fprint(stdout, string(data))
		if len(data) == 0 || data[len(data)-1] != '\n' {
			fmt.Fprintln(stdout)
		}
		return 0, nil
	default:
		return 2, fmt.Errorf("unknown config command %q", args[0])
	}
}

func runCompletion(args []string, stdout io.Writer) (int, error) {
	if len(args) == 0 {
		return 2, fmt.Errorf("completion requires shell name")
	}
	if args[0] == "install" {
		return runCompletionInstall(args[1:], stdout)
	}
	switch args[0] {
	case "zsh":
		printZshCompletion(stdout)
		return 0, nil
	default:
		return 2, fmt.Errorf("unsupported completion shell %q", args[0])
	}
}

func runCompletionInstall(args []string, stdout io.Writer) (int, error) {
	if len(args) == 0 {
		return 2, fmt.Errorf("completion install requires shell name")
	}
	switch args[0] {
	case "zsh":
		fs := flag.NewFlagSet("completion install zsh", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		path := fs.String("path", defaultZshCompletionPath(), "completion file path")
		zshrc := fs.String("zshrc", defaultZshrcPath(), "zshrc file path")
		updateZshrc := fs.Bool("update-zshrc", false, "add completion directory to zsh fpath")
		if err := fs.Parse(args[1:]); err != nil {
			return 2, err
		}
		if err := installZshCompletion(*path, *zshrc, *updateZshrc); err != nil {
			return 2, err
		}
		fmt.Fprintf(stdout, "Installed zsh completion to %s\n", *path)
		if *updateZshrc {
			fmt.Fprintf(stdout, "Updated zsh fpath in %s\n", *zshrc)
		} else {
			fmt.Fprintln(stdout, "Add `fpath=(~/.zfunc $fpath)` to ~/.zshrc if completion is not already configured.")
		}
		return 0, nil
	default:
		return 2, fmt.Errorf("unsupported completion shell %q", args[0])
	}
}

func runDoctor(stdout io.Writer) int {
	fmt.Fprintln(stdout, "Env Sentinel Doctor")
	fmt.Fprintln(stdout, "────────────────")
	writeDoctorRow(stdout, "Binary", doctorBinary())
	writeDoctorRow(stdout, "Config", doctorConfig(config.DefaultPath()))
	writeDoctorRow(stdout, "Network Cache", doctorFile(checks.DefaultNetworkCachePath(), "cache file exists", "cache file not found"))
	writeDoctorRow(stdout, "Completion", doctorCompletion(defaultZshCompletionPath(), defaultZshrcPath()))
	return 0
}

func runRules(stdout io.Writer) int {
	fmt.Fprintln(stdout, "China Signal Rules")
	fmt.Fprintln(stdout, "──────────────────")
	fmt.Fprintln(stdout, "Timezone")
	fmt.Fprintln(stdout, "  - Asia/Shanghai")
	fmt.Fprintln(stdout, "  - Asia/Urumqi")
	fmt.Fprintln(stdout, "Network")
	fmt.Fprintln(stdout, "  - country=CN")
	fmt.Fprintln(stdout, "  - DNS resolver country and timezone are checked against exit context")
	fmt.Fprintln(stdout, "  - hosting-like ASN names are informational exposure signals")
	fmt.Fprintln(stdout, "Device")
	fmt.Fprintln(stdout, "  - Chinese language, locale, input source, or device-name signals are informational")
	fmt.Fprintln(stdout, "Terms")
	for _, term := range checks.ChinaSignalTerms() {
		fmt.Fprintf(stdout, "  - %s\n", term)
	}
	return 0
}

func renderInspect(rep model.Report, section string) (string, error) {
	ids, title, err := inspectIDs(section)
	if err != nil {
		return "", err
	}
	allowed := map[string]bool{}
	for _, id := range ids {
		allowed[id] = true
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Inspect %s\n", title)
	fmt.Fprintln(&b, strings.Repeat("─", len("Inspect ")+len(title)))
	for _, check := range rep.Checks {
		if !allowed[check.ID] {
			continue
		}
		fmt.Fprintf(&b, "  %-14s %-5s %s\n", check.Title, inspectStatus(check.Status), check.Summary)
		for _, item := range check.Evidence {
			fmt.Fprintf(&b, "    - %s\n", item)
		}
		if check.Recommendation != "" {
			fmt.Fprintf(&b, "    Next  %s\n", check.Recommendation)
		}
	}
	return b.String(), nil
}

func inspectIDs(section string) ([]string, string, error) {
	switch section {
	case "shell":
		return []string{"timezone", "env_vars", "shell_files", "claude_config"}, "Shell", nil
	case "proxy":
		return []string{"system_proxy", "env_vars", "npm", "git", "brew"}, "Proxy", nil
	case "network":
		return []string{"network", "network_consistency"}, "Network", nil
	case "device":
		return []string{"device"}, "Device", nil
	case "tools":
		return []string{"npm", "git", "brew"}, "Tools", nil
	case "all":
		return []string{"timezone", "system_proxy", "device", "env_vars", "shell_files", "npm", "git", "brew", "claude_config", "network", "network_consistency"}, "All", nil
	default:
		return nil, "", fmt.Errorf("unknown inspect section %q", section)
	}
}

func inspectStatus(status model.Status) string {
	switch status {
	case model.StatusHigh:
		return "HIGH"
	case model.StatusWarning:
		return "WARN"
	case model.StatusNotice:
		return "NOTE"
	default:
		return "OK"
	}
}

func inspectStatusForSection(rep model.Report, section string) model.Status {
	ids, _, err := inspectIDs(section)
	if err != nil {
		return model.StatusHigh
	}
	allowed := map[string]bool{}
	for _, id := range ids {
		allowed[id] = true
	}
	status := model.StatusOK
	for _, check := range rep.Checks {
		if !allowed[check.ID] {
			continue
		}
		if check.Status == model.StatusHigh {
			return model.StatusHigh
		}
		if check.Status == model.StatusWarning {
			status = model.StatusWarning
		} else if check.Status == model.StatusNotice && status == model.StatusOK {
			status = model.StatusNotice
		}
	}
	return status
}

func writeDoctorRow(stdout io.Writer, label, detail string) {
	fmt.Fprintf(stdout, "  %-14s %s\n", label, detail)
}

func doctorBinary() string {
	path, err := exec.LookPath("envsentinel")
	if err != nil {
		return "not found in PATH"
	}
	return "found at " + path
}

func doctorConfig(path string) string {
	if path == "" {
		return "default path unavailable"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "not found at " + path
		}
		return "not readable: " + err.Error()
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return "empty at " + path
	}
	if _, err := config.Load(path); err != nil {
		return "invalid: " + err.Error()
	}
	return "readable at " + path
}

func doctorFile(path, okText, missingText string) string {
	if path == "" {
		return "path unavailable"
	}
	if info, err := os.Stat(path); err == nil {
		age := time.Since(info.ModTime()).Round(time.Second)
		if age < 0 {
			age = 0
		}
		return fmt.Sprintf("%s (%s, age %s)", okText, path, age)
	} else if os.IsNotExist(err) {
		return missingText + " at " + path
	} else {
		return "not readable: " + err.Error()
	}
}

func doctorCompletion(path, zshrc string) string {
	if path == "" {
		return "path unavailable"
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "zsh completion not installed at " + path
		}
		return "not readable: " + err.Error()
	}
	if !zshrcHasCompletionPath(zshrc, filepath.Dir(path)) {
		return fmt.Sprintf("zsh completion installed (%s, age %s), fpath not configured", path, time.Since(info.ModTime()).Round(time.Second))
	}
	return fmt.Sprintf("zsh completion installed (%s, age %s)", path, time.Since(info.ModTime()).Round(time.Second))
}

func installZshCompletion(path, zshrc string, updateZshrc bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(zshCompletionScript()), 0644); err != nil {
		return err
	}
	if !updateZshrc {
		return nil
	}
	return ensureZshCompletionPath(zshrc, filepath.Dir(path))
}

func ensureZshCompletionPath(zshrc, completionDir string) error {
	if zshrc == "" {
		return fmt.Errorf("zshrc path is empty")
	}
	if zshrcHasCompletionPath(zshrc, completionDir) {
		return nil
	}
	data, err := os.ReadFile(zshrc)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(data)
	line := fmt.Sprintf("fpath=(%q $fpath)\n", completionDir)
	if idx := strings.Index(text, "compinit"); idx >= 0 {
		start := strings.LastIndex(text[:idx], "\n")
		insertAt := 0
		if start >= 0 {
			insertAt = start + 1
		}
		text = text[:insertAt] + line + text[insertAt:]
	} else {
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += line
	}
	if err := os.MkdirAll(filepath.Dir(zshrc), 0700); err != nil {
		return err
	}
	if len(data) > 0 {
		backupPath := zshrc + ".bak.envsentinel." + time.Now().Format("20060102150405.000000000")
		if err := os.WriteFile(backupPath, data, 0600); err != nil {
			return err
		}
	}
	return os.WriteFile(zshrc, []byte(text), 0600)
}

func zshrcHasCompletionPath(zshrc, completionDir string) bool {
	data, err := os.ReadFile(zshrc)
	if err != nil {
		return false
	}
	text := string(data)
	if strings.Contains(text, completionDir) {
		return true
	}
	home, err := os.UserHomeDir()
	if err == nil && completionDir == filepath.Join(home, ".zfunc") {
		return strings.Contains(text, "~/.zfunc") ||
			strings.Contains(text, "$HOME/.zfunc")
	}
	return false
}

func defaultZshCompletionPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".zfunc", "_envsentinel")
}

func defaultZshrcPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".zshrc")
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

func printHelp(stdout io.Writer) {
	fmt.Fprint(stdout, `Env Sentinel

Usage:
  envsentinel --version
  envsentinel analyse [--json] [--no-network] [--verbose] [--explain] [--quiet] [--config path]
  envsentinel analyze [--json] [--no-network] [--verbose] [--explain] [--quiet] [--config path]
  envsentinel fix --dry-run [--config path]
  envsentinel config path
  envsentinel config init [--force] [--path path]
  envsentinel config show [--path path]
  envsentinel completion zsh
  envsentinel completion install zsh [--path path] [--update-zshrc]
  envsentinel doctor
  envsentinel inspect shell|proxy|network|device|tools|all [--no-network] [--config path]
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
  --config      Config file path (default ~/.config/envsentinel/config.json)
`)
}

func printZshCompletion(stdout io.Writer) {
	fmt.Fprint(stdout, zshCompletionScript())
}

func zshCompletionScript() string {
	return `#compdef envsentinel

_envsentinel() {
  local -a commands
  commands=(
    'analyse:check local environment signals'
    'analyze:alias for analyse'
    'fix:preview safe cleanup actions'
    'config:manage configuration file'
    'completion:print shell completion script'
    'doctor:check envsentinel installation'
    'inspect:show one focused check group'
    'rules:show built-in signal rules'
  )

  _arguments -C \
    '(-h --help)'{-h,--help}'[show help]' \
    '(-v --version)'{-v,--version}'[show version]' \
    '1:command:->command' \
    '*::arg:->args'

  case $state in
    command)
      _describe 'command' commands
      ;;
    args)
      case $words[2] in
        analyse|analyze)
          _arguments \
            '--json[output JSON]' \
            '--no-network[skip network exit check]' \
            '--verbose[show verified details]' \
            '--explain[show rule explanations]' \
            '--quiet[print only clear, review, or high]' \
            '--config=[config file path]:file:_files'
          ;;
        fix)
          _arguments \
            '--dry-run[preview fix actions without changing files]' \
            '--config=[config file path]:file:_files'
          ;;
        config)
          _arguments \
            '1:config command:(path init show)' \
            '--force[overwrite existing config]' \
            '--path=[config file path]:file:_files'
          ;;
        completion)
          _arguments \
            '1:completion command:(zsh install)' \
            '2:shell:(zsh)' \
            '--path=[completion file path]:file:_files' \
            '--zshrc=[zshrc file path]:file:_files' \
            '--update-zshrc[add completion directory to zsh fpath]'
          ;;
        inspect)
          _arguments \
            '1:section:(shell proxy network device tools all)' \
            '--no-network[skip network exit check]' \
            '--config=[config file path]:file:_files'
          ;;
      esac
      ;;
  esac
}

_envsentinel "$@"
`
}
