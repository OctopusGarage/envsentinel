package report

import (
	"fmt"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

// Terminal renders the report for terminal output.
func Terminal(rep model.Report, opts Options) string {
	var b strings.Builder

	counts := countStatuses(rep.Checks)
	headerParts := []string{countSummary(counts)}
	if rep.DurationMS > 0 {
		headerParts = append(headerParts, formatDuration(rep.DurationMS))
	}
	fmt.Fprintf(&b, "Env Sentinel  China Signal %s  %s\n", colorize(headerStatus(rep.Overall.Status), rep.Overall.Status, opts), strings.Join(headerParts, " · "))
	b.WriteString(colorize(strings.Repeat("─", 56), model.StatusNotice, opts))
	b.WriteString("\n\n")

	findings := filterChecks(rep.Checks, model.StatusHigh, model.StatusWarning)
	notices := filterChecks(rep.Checks, model.StatusNotice)
	okChecks := filterChecks(rep.Checks, model.StatusOK)

	if len(findings) == 0 {
		b.WriteString("No China-related signals found.\n")
	} else {
		b.WriteString(colorize("Findings", model.StatusHigh, opts))
		b.WriteString("\n")
		writeChecks(&b, findings, true, opts)
	}

	if len(notices) > 0 {
		b.WriteString("\n")
		b.WriteString(colorize("Notices", model.StatusNotice, opts))
		b.WriteString("\n")
		writeChecks(&b, notices, opts.Verbose, opts)
	}

	if opts.Verbose && len(okChecks) > 0 {
		b.WriteString("\n")
		b.WriteString(colorize("Verified", model.StatusOK, opts))
		b.WriteString("\n")
		writeChecks(&b, okChecks, true, opts)
	} else if !opts.Verbose && len(okChecks) > 0 {
		fmt.Fprintf(&b, "\nVerified  %d checks clean%s  (use --verbose to show)\n", len(okChecks), networkSuffix(okChecks))
		if lines := networkSelfCheckInline(okChecks); len(lines) > 0 {
			b.WriteString(lines)
		}
	}

	b.WriteString("\n")
	if len(findings) == 0 {
		if opts.Explain {
			b.WriteString("Next  No action needed.\n")
		} else if opts.Verbose {
			b.WriteString("Next  No action needed. Use --explain for rules.\n")
		} else {
			b.WriteString("Next  No action needed. Use --verbose for details.\n")
		}
	} else {
		b.WriteString("Next  Review HIGH/WARN rows, then re-run `envsentinel analyse`.\n")
	}

	return b.String()
}

type statusCounts struct {
	high    int
	warning int
	notice  int
	ok      int
}

func countStatuses(checks []model.CheckResult) statusCounts {
	var counts statusCounts
	for _, check := range checks {
		switch check.Status {
		case model.StatusHigh:
			counts.high++
		case model.StatusWarning:
			counts.warning++
		case model.StatusNotice:
			counts.notice++
		default:
			counts.ok++
		}
	}
	return counts
}

func countSummary(counts statusCounts) string {
	parts := []string{}
	if counts.high > 0 {
		parts = append(parts, plural(counts.high, "high"))
	}
	if counts.warning > 0 {
		parts = append(parts, plural(counts.warning, "warn"))
	}
	if counts.ok > 0 {
		parts = append(parts, plural(counts.ok, "clean"))
	}
	if counts.notice > 0 {
		parts = append(parts, plural(counts.notice, "notice"))
	}
	if len(parts) == 0 {
		return "no checks"
	}
	return strings.Join(parts, " · ")
}

func filterChecks(checks []model.CheckResult, statuses ...model.Status) []model.CheckResult {
	allowed := map[model.Status]bool{}
	for _, status := range statuses {
		allowed[status] = true
	}
	out := []model.CheckResult{}
	for _, check := range checks {
		if allowed[check.Status] {
			out = append(out, check)
		}
	}
	return out
}

func writeChecks(b *strings.Builder, checks []model.CheckResult, evidence bool, opts Options) {
	for _, check := range checks {
		fmt.Fprintf(b, "  %-14s %-5s %s%s\n", displayTitle(check), colorize(shortStatus(check.Status), check.Status, opts), displaySummary(check, evidence), durationSuffix(check))
		if evidence {
			for _, item := range check.Evidence {
				fmt.Fprintf(b, "    %s\n", formatEvidence(item))
			}
			for _, line := range networkSelfCheckLines(check) {
				fmt.Fprintf(b, "    %s\n", line)
			}
		}
		if opts.Explain {
			if rule := ruleText(check.ID); rule != "" {
				fmt.Fprintf(b, "    Rule  %s\n", rule)
			}
		}
	}
}

func networkSuffix(checks []model.CheckResult) string {
	for _, check := range checks {
		if check.Title == "Network" {
			country := model.NetworkCountry(check)
			if country != "" {
				return " · network " + country
			}
		}
	}
	return ""
}
