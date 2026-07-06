package checks

import (
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/redact"
)

func EvaluateEnvVars(env []string) model.CheckResult {
	evidence := []string{}
	status := model.StatusOK

	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || !interestingKey(key) {
			continue
		}
		line := key + "=" + redact.Value(value)
		evidence = append(evidence, redact.Line(line))
		if hasChinaSignal(entry) {
			status = model.StatusHigh
		} else if isHighRiskKey(key) && status != model.StatusHigh {
			status = model.StatusWarning
		} else if status == model.StatusOK {
			status = model.StatusNotice
		}
	}

	if len(evidence) == 0 {
		return model.CheckResult{
			ID:      "env_vars",
			Title:   "Env Vars",
			Status:  model.StatusOK,
			Summary: "no proxy or Claude base URL variables found",
		}
	}

	return model.CheckResult{
		ID:             "env_vars",
		Title:          "Env Vars",
		Status:         status,
		Summary:        envSummary(status),
		Evidence:       evidence,
		Recommendation: "Remove proxy or custom Anthropic base URL values from shell startup files if they are unintended.",
	}
}

func interestingKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	return strings.Contains(key, "proxy") ||
		strings.Contains(key, "anthropic") ||
		strings.Contains(key, "claude") ||
		strings.Contains(key, "base_url") ||
		strings.Contains(key, "api_base")
}

func isHighRiskKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	return strings.Contains(key, "anthropic_base_url") || strings.Contains(key, "base_url")
}

func envSummary(status model.Status) string {
	if status == model.StatusHigh {
		return "China-related proxy or endpoint signal found"
	}
	if status == model.StatusWarning {
		return "custom Claude endpoint variable found"
	}
	return "proxy-like environment variables found, no China signal"
}
