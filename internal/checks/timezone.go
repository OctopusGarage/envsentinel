package checks

import (
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func ClassifyTimezone(zone string) model.Status {
	switch strings.TrimSpace(zone) {
	case "":
		return model.StatusNotice
	case "Asia/Shanghai", "Asia/Urumqi":
		return model.StatusHigh
	default:
		return model.StatusOK
	}
}

func EvaluateTimezone(zones []string) model.CheckResult {
	cleaned := uniqueNonEmpty(zones)
	if len(cleaned) == 0 {
		return model.CheckResult{
			ID:             "timezone",
			Title:          "Timezone",
			Status:         model.StatusNotice,
			Summary:        "timezone could not be detected",
			Recommendation: "Check your system timezone manually.",
		}
	}

	status := model.StatusOK
	for _, zone := range cleaned {
		if model.Severity(ClassifyTimezone(zone)) > model.Severity(status) {
			status = ClassifyTimezone(zone)
		}
	}

	return model.CheckResult{
		ID:             "timezone",
		Title:          "Timezone",
		Status:         status,
		Summary:        timezoneSummary(status, cleaned[0]),
		Evidence:       cleaned,
		Recommendation: timezoneRecommendation(status),
	}
}

func timezoneSummary(status model.Status, zone string) string {
	switch status {
	case model.StatusHigh:
		return "mainland China timezone detected"
	case model.StatusNotice:
		return "timezone detection returned incomplete data"
	default:
		return zone
	}
}

func timezoneRecommendation(status model.Status) string {
	switch status {
	case model.StatusHigh:
		return "Review whether your system timezone exposes a mainland China signal."
	case model.StatusNotice:
		return "Run the check again or inspect /etc/localtime manually."
	default:
		return ""
	}
}
