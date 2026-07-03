package checks

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/redact"
)

type CommandSpec struct {
	Name string
	Args []string
}

type CommandValue struct {
	Name  string
	Value string
	Err   error
}

func CollectCommandValues(tool string, runner model.CommandRunner, specs []CommandSpec) []CommandValue {
	values := make([]CommandValue, 0, len(specs))
	for _, spec := range specs {
		out, err := runner(tool, spec.Args...)
		values = append(values, CommandValue{
			Name:  spec.Name,
			Value: strings.TrimSpace(out),
			Err:   err,
		})
	}
	return values
}

func EvaluateCommandValues(tool string, values []CommandValue) model.CheckResult {
	evidence := []string{}
	hasErrors := false
	status := model.StatusOK

	for _, value := range values {
		if value.Err != nil {
			if !isUnsetConfigValue(value) {
				hasErrors = true
			}
			continue
		}
		if isEmptyConfigValue(value.Value) {
			continue
		}
		evidence = append(evidence, value.Name+"="+redact.Value(value.Value))
		if hasChinaSignal(value.Value) {
			status = model.StatusHigh
		} else if status == model.StatusOK {
			status = model.StatusNotice
		}
	}

	title := toolTitle(tool)
	if len(evidence) == 0 {
		status := model.StatusOK
		summary := "no proxy configuration found"
		if hasErrors {
			status = model.StatusNotice
			summary = tool + " unavailable or returned no usable data"
		}
		return model.CheckResult{
			ID:      tool,
			Title:   title,
			Status:  status,
			Summary: summary,
		}
	}

	return model.CheckResult{
		ID:             tool,
		Title:          title,
		Status:         status,
		Summary:        commandValuesSummary(status),
		Evidence:       evidence,
		Recommendation: commandValuesRecommendation(status, tool),
	}
}

func isUnsetConfigValue(value CommandValue) bool {
	return strings.TrimSpace(value.Value) == "" && strings.Contains(value.Err.Error(), "exit status 1")
}

func EvaluateBrewConfig(values []CommandValue) model.CheckResult {
	evidence := []string{}
	status := model.StatusOK
	hasErrors := false
	for _, value := range values {
		if value.Err != nil {
			hasErrors = true
			continue
		}
		for _, line := range strings.Split(value.Value, "\n") {
			if strings.Contains(strings.ToLower(line), "proxy") {
				evidence = append(evidence, redact.Line(strings.TrimSpace(line)))
				if hasChinaSignal(line) {
					status = model.StatusHigh
				} else if status == model.StatusOK {
					status = model.StatusNotice
				}
			}
		}
	}

	if len(evidence) == 0 {
		status := model.StatusOK
		summary := "no proxy configuration found"
		if hasErrors {
			status = model.StatusNotice
			summary = "brew unavailable or returned no usable data"
		}
		return model.CheckResult{
			ID:      "brew",
			Title:   "Homebrew",
			Status:  status,
			Summary: summary,
		}
	}

	return model.CheckResult{
		ID:             "brew",
		Title:          "Homebrew",
		Status:         status,
		Summary:        commandValuesSummary(status),
		Evidence:       evidence,
		Recommendation: commandValuesRecommendation(status, "Homebrew"),
	}
}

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

func isEmptyConfigValue(value string) bool {
	value = strings.TrimSpace(strings.ToLower(value))
	return value == "" || value == "null" || value == "undefined" || value == "<nil>"
}

func toolTitle(tool string) string {
	switch tool {
	case "npm":
		return "npm"
	case "git":
		return "Git"
	case "brew":
		return "Homebrew"
	default:
		return tool
	}
}

func commandValuesSummary(status model.Status) string {
	if status == model.StatusHigh {
		return "China-related proxy configuration found"
	}
	return "proxy configuration found, no China signal"
}

func commandValuesRecommendation(status model.Status, tool string) string {
	if status == model.StatusHigh {
		return "Review " + tool + " proxy settings because they contain China-related provider or domain signals."
	}
	return "This is not a China signal by itself; remove stale proxy settings from " + tool + " if unintended."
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
