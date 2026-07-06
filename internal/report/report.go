package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

type Options struct {
	Verbose bool
	Color   bool
	Explain bool
}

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

func JSON(rep model.Report) (string, error) {
	bytes, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes) + "\n", nil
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

func plural(n int, label string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, label)
	}
	return fmt.Sprintf("%d %s", n, label)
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

// networkSelfCheckLines returns click-to-open URLs for checking the current
// exit IP for cleanliness, fraud score, abuse history, and WebRTC leaks. Only
// emitted for the network check when evidence contains a usable IP address.
func networkSelfCheckLines(check model.CheckResult) []string {
	if check.ID != "network" {
		return nil
	}
	ip := networkSelfCheckIP(check.Evidence)
	if ip == "" {
		return nil
	}
	return []string{
		fmt.Sprintf("Self-check IP  ping0.cc -- %s", ping0URL()),
		fmt.Sprintf("              scamalytics.com/ip/%s -- %s", ip, scamalyticsURL(ip)),
		fmt.Sprintf("              abuseipdb.com/check/%s -- %s", ip, abuseIPDBURL(ip)),
		"              browserleaks.com/webrtc  (WebRTC leak check)",
	}
}

func networkSelfCheckIP(evidence []string) string {
	if len(evidence) == 0 {
		return ""
	}
	head := evidence[0]
	value, _, ok := strings.Cut(head, "=")
	ip := head
	if ok {
		ip = value
	}
	ip = strings.TrimSpace(ip)
	if ip == "" || strings.ContainsAny(ip, " \t") || !strings.Contains(ip, ".") {
		return ""
	}
	return ip
}

func ping0URL() string { return "https://ping0.cc" }

func scamalyticsURL(ip string) string {
	return "https://scamalytics.com/ip/" + ip
}

func abuseIPDBURL(ip string) string {
	return "https://www.abuseipdb.com/check/" + ip
}

func durationSuffix(check model.CheckResult) string {
	if check.DurationMS <= 0 {
		return ""
	}
	return "  " + formatDuration(check.DurationMS)
}

func ruleText(id string) string {
	switch id {
	case "timezone":
		return "Only Asia/Shanghai and Asia/Urumqi are China timezone signals."
	case "system_proxy":
		return "Localhost proxy is informational; China provider/domain targets are high signals."
	case "device":
		return "Language, locale, input source, and device names are informational local exposure signals."
	case "env_vars":
		return "Proxy variables are informational unless they contain China-related endpoint terms."
	case "shell_files":
		return "Shell files are scanned for China domains/providers and Claude endpoint overrides."
	case "npm", "git", "brew":
		return "Tool proxy config is informational unless the value contains China-related provider or domain terms."
	case "claude_config":
		return "Claude settings are high only when custom endpoints/models contain China-related terms."
	case "network":
		return "CN is a China network signal; non-China exits are OK."
	case "network_consistency":
		return "DNS, timezone, and hosting-like ASN signals are checked for obvious local/exit inconsistency."
	default:
		return ""
	}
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

func networkSuffix(checks []model.CheckResult) string {
	for _, check := range checks {
		if check.Title == "Network" {
			country := networkCountry(check)
			if country != "" {
				return " · network " + country
			}
		}
	}
	return ""
}

func networkCountry(check model.CheckResult) string {
	if len(check.Evidence) >= 2 && len(check.Evidence[1]) == 2 {
		return check.Evidence[1]
	}
	if check.Summary == "" {
		return ""
	}
	country, _, _ := strings.Cut(check.Summary, " ")
	country = strings.Trim(country, " ·")
	if len(country) == 2 {
		return country
	}
	return ""
}

// networkSelfCheckInline returns the click-to-open self-check URLs prefixed by
// a "Self-check ..." tag, ready to drop under the compact Verified line. It
// only fires for the network check when an IP address is known.
func networkSelfCheckInline(okChecks []model.CheckResult) string {
	for _, check := range okChecks {
		if check.ID != "network" {
			continue
		}
		ip := networkSelfCheckIP(check.Evidence)
		if ip == "" {
			continue
		}
		var b strings.Builder
		fmt.Fprintf(&b, "          Self-check IP  ping0.cc — https://ping0.cc\n")
		fmt.Fprintf(&b, "                     scamalytics.com/ip/%s — %s\n", ip, scamalyticsURL(ip))
		fmt.Fprintf(&b, "                     abuseipdb.com/check/%s — %s\n", ip, abuseIPDBURL(ip))
		b.WriteString("                     browserleaks.com/webrtc  (WebRTC leak)\n")
		return b.String()
	}
	return ""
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
