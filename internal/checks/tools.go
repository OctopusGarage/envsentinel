package checks

import (
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/redact"
)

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
