package checks

import (
	"net"
	"sort"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

type resolverProfile struct {
	Country  string
	Provider string
}

var knownDNSResolvers = map[string]resolverProfile{
	"1.0.0.1":         {Country: "US", Provider: "Cloudflare"},
	"1.1.1.1":         {Country: "US", Provider: "Cloudflare"},
	"8.8.4.4":         {Country: "US", Provider: "Google"},
	"8.8.8.8":         {Country: "US", Provider: "Google"},
	"9.9.9.9":         {Country: "CH", Provider: "Quad9"},
	"64.6.64.6":       {Country: "US", Provider: "Verisign"},
	"76.76.2.0":       {Country: "US", Provider: "Control D"},
	"94.140.14.14":    {Country: "CY", Provider: "AdGuard DNS"},
	"114.114.114.114": {Country: "CN", Provider: "114DNS"},
	"119.29.29.29":    {Country: "CN", Provider: "DNSPod"},
	"180.76.76.76":    {Country: "CN", Provider: "Baidu DNS"},
	"223.5.5.5":       {Country: "CN", Provider: "AliDNS"},
	"223.6.6.6":       {Country: "CN", Provider: "AliDNS"},
}

func ParseDNSResolvers(raw string) []string {
	seen := map[string]bool{}
	resolvers := []string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "nameserver[") {
			continue
		}
		_, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if net.ParseIP(value) == nil || seen[value] {
			continue
		}
		seen[value] = true
		resolvers = append(resolvers, value)
	}
	return resolvers
}

func EvaluateNetworkConsistency(network model.CheckResult, timezones []string, dnsResolvers []string) model.CheckResult {
	exitCountry := networkCountry(network)
	exitOrg := networkOrg(network)
	evidence := []string{}
	if exitCountry != "" {
		evidence = append(evidence, "exit_country="+exitCountry)
	}
	if exitOrg != "" {
		evidence = append(evidence, "exit_org="+exitOrg)
	}

	status := model.StatusOK
	reasons := []string{}
	if exitCountry == "" {
		status = model.StatusNotice
		reasons = append(reasons, "exit country unavailable")
	}

	if hostingLikeOrg(exitOrg) {
		status = maxStatus(status, model.StatusNotice)
		reasons = append(reasons, "hosting-like ASN")
	}

	for _, zone := range uniqueNonEmpty(timezones) {
		evidence = append(evidence, "timezone="+zone)
		if timezoneMismatch(exitCountry, zone) {
			status = maxStatus(status, model.StatusWarning)
			reasons = append(reasons, "timezone mismatch")
		}
	}

	for _, resolver := range uniqueNonEmpty(dnsResolvers) {
		item := "dns=" + resolver
		profile, known := knownDNSResolvers[resolver]
		if known {
			item += " (" + profile.Country + " " + profile.Provider + ")"
			if profile.Country == "CN" && exitCountry != "" && exitCountry != "CN" {
				status = maxStatus(status, model.StatusWarning)
				reasons = append(reasons, "DNS resolver country mismatch")
			} else if exitCountry != "" && profile.Country != "" && profile.Country != exitCountry && profile.Country != "US" {
				status = maxStatus(status, model.StatusNotice)
				reasons = append(reasons, "DNS resolver differs from exit country")
			}
		} else if !isPrivateResolver(resolver) {
			item += " (country unknown)"
			status = maxStatus(status, model.StatusNotice)
			reasons = append(reasons, "DNS resolver country unknown")
		}
		evidence = append(evidence, item)
	}

	if len(dnsResolvers) == 0 {
		status = maxStatus(status, model.StatusNotice)
		reasons = append(reasons, "DNS resolvers not detected")
	}

	return model.CheckResult{
		ID:             "network_consistency",
		Title:          "Network Consistency",
		Status:         status,
		Summary:        networkConsistencySummary(status, reasons),
		Evidence:       evidence,
		Recommendation: networkConsistencyRecommendation(status),
	}
}

func networkOrg(check model.CheckResult) string {
	if len(check.Evidence) >= 5 {
		return check.Evidence[4]
	}
	if strings.Contains(check.Summary, " · ") {
		_, org, ok := strings.Cut(check.Summary, " · ")
		if ok {
			org, _, _ = strings.Cut(org, " · cached")
			return strings.TrimSpace(org)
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

func hostingLikeOrg(org string) bool {
	lower := strings.ToLower(org)
	terms := []string{
		"hosting", "host", "cloud", "data center", "datacenter", "colo", "vps",
		"leaseweb", "digitalocean", "linode", "vultr", "hetzner", "ovh",
		"amazon", "aws", "google", "microsoft", "azure", "tencent", "alibaba", "xtom",
	}
	for _, term := range terms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

func timezoneMismatch(exitCountry, zone string) bool {
	if exitCountry == "" || zone == "" {
		return false
	}
	if zone == "Asia/Shanghai" || zone == "Asia/Urumqi" {
		return exitCountry != "CN"
	}
	if exitCountry == "CN" {
		return zone != "Asia/Shanghai" && zone != "Asia/Urumqi"
	}
	return false
}

func isPrivateResolver(value string) bool {
	ip := net.ParseIP(value)
	if ip == nil {
		return false
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()
}

func maxStatus(a, b model.Status) model.Status {
	if severity(b) > severity(a) {
		return b
	}
	return a
}

func networkConsistencySummary(status model.Status, reasons []string) string {
	reasons = uniqueStrings(reasons)
	if len(reasons) == 0 {
		return "exit, DNS, timezone, and ASN signals look consistent"
	}
	if status == model.StatusWarning {
		return strings.Join(reasons, "; ")
	}
	return strings.Join(reasons, "; ")
}

func networkConsistencyRecommendation(status model.Status) string {
	if status == model.StatusWarning {
		return "Review network consistency because local DNS or timezone signals differ from the exit context."
	}
	if status == model.StatusNotice {
		return "Review informational network exposure signals if they are unexpected."
	}
	return ""
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}
