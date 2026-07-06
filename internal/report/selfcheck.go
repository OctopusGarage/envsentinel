package report

import (
	"fmt"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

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
