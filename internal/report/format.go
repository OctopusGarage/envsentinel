package report

import (
	"fmt"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

type Options struct {
	Verbose bool
	Color   bool
	Explain bool
}

func headerStatus(status model.Status) string {
	switch status {
	case model.StatusHigh:
		return "● High"
	case model.StatusWarning:
		return "● Review"
	case model.StatusNotice:
		return "● Clear"
	default:
		return "● Clear"
	}
}

func formatDuration(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	whole := ms / 1000
	tenths := (ms % 1000) / 100
	if tenths == 0 {
		return fmt.Sprintf("%ds", whole)
	}
	return fmt.Sprintf("%d.%ds", whole, tenths)
}

func plural(n int, label string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, label)
	}
	return fmt.Sprintf("%d %ss", n, label)
}

func displayTitle(check model.CheckResult) string {
	if check.Title == "Git" && hasLocalhostProxyEvidence(check.Evidence) {
		return "Git Proxy"
	}
	return check.Title
}

func displaySummary(check model.CheckResult, verbose bool) string {
	if !verbose && hasLocalhostProxyEvidence(check.Evidence) {
		return "localhost:7890"
	}
	if verbose && check.Status == model.StatusOK && isGenericCleanSummary(check) {
		return "clean"
	}
	return check.Summary
}

func isGenericCleanSummary(check model.CheckResult) bool {
	switch check.Title {
	case "Timezone", "Network", "Network Consistency", "System Proxy":
		return false
	default:
		return strings.Contains(check.Summary, "no ") ||
			strings.Contains(check.Summary, "clean") ||
			strings.Contains(check.Summary, "not found")
	}
}

func hasLocalhostProxyEvidence(evidence []string) bool {
	if len(evidence) == 0 {
		return false
	}
	for _, item := range evidence {
		if !strings.Contains(item, "127.0.0.1:7890") && !strings.Contains(item, "localhost:7890") {
			return false
		}
	}
	return true
}

func formatEvidence(item string) string {
	key, value, ok := strings.Cut(item, "=")
	if !ok {
		return "- " + item
	}
	return fmt.Sprintf("%-13s %s", key, value)
}

func shortStatus(status model.Status) string {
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

func colorize(value string, status model.Status, opts Options) string {
	if !opts.Color {
		return value
	}
	color := "36"
	switch status {
	case model.StatusHigh:
		color = "31"
	case model.StatusWarning:
		color = "33"
	case model.StatusNotice:
		color = "36"
	case model.StatusOK:
		color = "32"
	}
	return "\x1b[" + color + "m" + value + "\x1b[0m"
}

func durationSuffix(check model.CheckResult) string {
	if check.DurationMS <= 0 {
		return ""
	}
	return "  " + formatDuration(check.DurationMS)
}
