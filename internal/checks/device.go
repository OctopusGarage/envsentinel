package checks

import (
	"strings"
	"unicode"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

type DeviceInfo struct {
	Languages     string
	Locale        string
	InputSources  string
	ComputerName  string
	HostName      string
	LocalHostName string
}

func EvaluateDeviceLocality(info DeviceInfo) model.CheckResult {
	evidence := []string{}
	if strings.TrimSpace(info.Languages) != "" {
		evidence = append(evidence, "languages="+compactDiagnostic(info.Languages))
	}
	if strings.TrimSpace(info.Locale) != "" {
		evidence = append(evidence, "locale="+compactDiagnostic(info.Locale))
	}
	if strings.TrimSpace(info.InputSources) != "" {
		evidence = append(evidence, "input_sources="+compactDiagnostic(info.InputSources))
	}
	for _, named := range []struct {
		key   string
		value string
	}{
		{key: "computer_name", value: info.ComputerName},
		{key: "host_name", value: info.HostName},
		{key: "local_host_name", value: info.LocalHostName},
	} {
		if strings.TrimSpace(named.value) != "" {
			evidence = append(evidence, named.key+"="+strings.TrimSpace(named.value))
		}
	}

	signals := []string{}
	if hasDeviceLocalitySignal(info.Languages) {
		signals = append(signals, "Chinese language preference")
	}
	if hasDeviceLocalitySignal(info.Locale) {
		signals = append(signals, "China locale")
	}
	if hasDeviceLocalitySignal(info.InputSources) {
		signals = append(signals, "Chinese input source")
	}
	if hasCJK(info.ComputerName) || hasCJK(info.HostName) || hasCJK(info.LocalHostName) {
		signals = append(signals, "CJK device name")
	}

	if len(evidence) == 0 {
		return model.CheckResult{
			ID:             "device",
			Title:          "Device",
			Status:         model.StatusNotice,
			Summary:        "device locality details not detected",
			Recommendation: "Run on macOS with defaults/scutil available for local device checks.",
		}
	}
	if len(signals) == 0 {
		return model.CheckResult{
			ID:       "device",
			Title:    "Device",
			Status:   model.StatusOK,
			Summary:  "language, locale, input source, and device names look neutral",
			Evidence: evidence,
		}
	}
	return model.CheckResult{
		ID:             "device",
		Title:          "Device",
		Status:         model.StatusNotice,
		Summary:        strings.Join(uniqueStrings(signals), "; "),
		Evidence:       evidence,
		Recommendation: "Review local language, input source, or device-name exposure if these signals are unintended.",
	}
}

func hasDeviceLocalitySignal(value string) bool {
	lower := strings.ToLower(value)
	terms := []string{
		"zh-hans", "zh_hans", "zh-cn", "zh_cn", "hans", "simplified chinese",
		"pinyin", "shuangpin", "wubi", "cangjie", "scim", "tcim", "itabc",
	}
	for _, term := range terms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return hasCJK(value)
}

func hasCJK(value string) bool {
	for _, r := range value {
		if unicode.In(r, unicode.Han) {
			return true
		}
	}
	return false
}

func compactDiagnostic(value string) string {
	fields := strings.Fields(strings.TrimSpace(value))
	if len(fields) == 0 {
		return ""
	}
	out := strings.Join(fields, " ")
	if len(out) > 180 {
		return out[:180] + "..."
	}
	return out
}
