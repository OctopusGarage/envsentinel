package checks

import (
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/sys"
)

func EvaluateSystemProxy(info sys.SystemProxyInfo) model.CheckResult {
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
