package checks

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/redact"
)

func ReadClaudeSettings(path string) model.CheckResult {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return model.CheckResult{
				ID:      "claude_config",
				Title:   "Claude Config",
				Status:  model.StatusOK,
				Summary: "settings.json not found",
			}
		}
		return model.CheckResult{
			ID:      "claude_config",
			Title:   "Claude Config",
			Status:  model.StatusNotice,
			Summary: "settings.json could not be read",
		}
	}

	evidence := scanClaudeSettings(data)
	if len(evidence) == 0 {
		return model.CheckResult{
			ID:      "claude_config",
			Title:   "Claude Config",
			Status:  model.StatusOK,
			Summary: "no proxy or base URL settings found",
		}
	}

	status := model.StatusWarning
	if hasChinaSignal(strings.Join(evidence, " ")) {
		status = model.StatusHigh
	}

	return model.CheckResult{
		ID:             "claude_config",
		Title:          "Claude Config",
		Status:         status,
		Summary:        claudeSettingsSummary(status),
		Evidence:       evidence,
		Recommendation: claudeSettingsRecommendation(status),
	}
}

func scanClaudeSettings(data []byte) []string {
	evidence := []string{}
	var parsed any
	if err := json.Unmarshal(data, &parsed); err == nil {
		walkJSON("", parsed, &evidence)
		return evidence
	}
	for _, line := range strings.Split(string(data), "\n") {
		if interestingLine(line) {
			evidence = append(evidence, redact.Line(strings.TrimSpace(line)))
		}
	}
	return evidence
}

func walkJSON(prefix string, value any, evidence *[]string) {
	switch typed := value.(type) {
	case map[string]any:
		for key, nested := range typed {
			next := key
			if prefix != "" {
				next = prefix + "." + key
			}
			if interestingSettingsKey(key) {
				*evidence = append(*evidence, next+"="+redact.Value(toString(nested)))
			}
			walkJSON(next, nested, evidence)
		}
	case []any:
		for _, nested := range typed {
			walkJSON(prefix, nested, evidence)
		}
	}
}

func interestingSettingsKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	return strings.Contains(key, "proxy") ||
		strings.Contains(key, "anthropic") ||
		strings.Contains(key, "base_url") ||
		strings.Contains(key, "api_base")
}

func toString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	default:
		bytes, _ := json.Marshal(typed)
		return string(bytes)
	}
}

func claudeSettingsSummary(status model.Status) string {
	if status == model.StatusHigh {
		return "China-related Claude or Anthropic endpoint settings found"
	}
	return "custom Claude or Anthropic endpoint settings found, no China signal"
}

func claudeSettingsRecommendation(status model.Status) string {
	if status == model.StatusHigh {
		return "Back up settings.json, then remove China-related proxy/base URL values if unintended."
	}
	return "Custom endpoint settings are not China signals by themselves; review whether they are intended."
}
