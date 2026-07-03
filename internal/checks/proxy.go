package checks

import (
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

type SystemProxyInfo struct {
	Enabled bool
	HTTP    string
	HTTPS   string
	SOCKS   string
}

func ParseSystemProxy(raw string) SystemProxyInfo {
	values := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}

	info := SystemProxyInfo{}
	if values["HTTPEnable"] == "1" {
		info.Enabled = true
		info.HTTP = joinHostPort(values["HTTPProxy"], values["HTTPPort"])
	}
	if values["HTTPSEnable"] == "1" {
		info.Enabled = true
		info.HTTPS = joinHostPort(values["HTTPSProxy"], values["HTTPSPort"])
	}
	if values["SOCKSEnable"] == "1" {
		info.Enabled = true
		info.SOCKS = joinHostPort(values["SOCKSProxy"], values["SOCKSPort"])
	}
	return info
}

func EvaluateSystemProxy(info SystemProxyInfo) model.CheckResult {
	if !info.Enabled {
		return model.CheckResult{
			ID:      "system_proxy",
			Title:   "System Proxy",
			Status:  model.StatusOK,
			Summary: "HTTP/HTTPS/SOCKS disabled",
		}
	}

	evidence := []string{}
	if info.HTTP != "" {
		evidence = append(evidence, "HTTP "+info.HTTP)
	}
	if info.HTTPS != "" {
		evidence = append(evidence, "HTTPS "+info.HTTPS)
	}
	if info.SOCKS != "" {
		evidence = append(evidence, "SOCKS "+info.SOCKS)
	}

	status := model.StatusNotice
	summary := "macOS system proxy is enabled"
	recommendation := "This is not a China signal by itself; review only if the proxy target is unintended."
	if hasChinaSignal(strings.Join(evidence, " ")) {
		status = model.StatusHigh
		summary = "macOS system proxy target has China-related signal"
		recommendation = "Review proxy settings because the target contains China-related provider or domain signals."
	}

	return model.CheckResult{
		ID:             "system_proxy",
		Title:          "System Proxy",
		Status:         status,
		Summary:        summary,
		Evidence:       evidence,
		Recommendation: recommendation,
	}
}

func joinHostPort(host string, port string) string {
	host = strings.TrimSpace(host)
	port = strings.TrimSpace(port)
	if host == "" {
		return ""
	}
	if port == "" {
		return host
	}
	return host + ":" + port
}
