package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/checks"
	"github.com/OctopusGarage/envsentinel/internal/config"
	"github.com/OctopusGarage/envsentinel/internal/model"
)

func runInspect(args []string, stdout io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "inspect requires shell, proxy, network, device, tools, browser, or all")
		return 2
	}
	section := args[0]
	fs := flag.NewFlagSet("inspect "+section, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	noNetwork := fs.Bool("no-network", false, "skip network exit check")
	browserDir := fs.String("browser-dir", checks.DefaultBrowserDetectorDir(), "browser detector directory")
	configPath := fs.String("config", config.DefaultPath(), "config file path")
	if err := fs.Parse(args[1:]); err != nil {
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
	rep := checks.BuildReportFromSystemOptions(checks.SystemOptions{
		SkipNetwork:     skipNetwork,
		Endpoint:        cfg.NetworkEndpoint,
		NetworkCacheTTL: cfg.NetworkCacheTTL(),
	})
	if section == "browser" || section == "all" {
		rep.Checks = append(rep.Checks, checks.EvaluateBrowser(*browserDir))
	}
	out, err := renderInspect(rep, section)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	fmt.Fprint(stdout, out)
	return exitCodeForStatus(inspectStatusForSection(rep, section))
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
	case "browser":
		return []string{"browser"}, "Browser", nil
	case "tools":
		return []string{"npm", "git", "brew"}, "Tools", nil
	case "all":
		return []string{"timezone", "system_proxy", "device", "env_vars", "shell_files", "npm", "git", "brew", "claude_config", "network", "network_consistency", "browser"}, "All", nil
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
