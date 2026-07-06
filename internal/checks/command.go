package checks

import (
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
