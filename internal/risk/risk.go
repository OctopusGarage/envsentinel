package risk

import "github.com/OctopusGarage/envsentinel/internal/model"

func Aggregate(checks []model.CheckResult) model.Overall {
	status := model.StatusOK
	points := 0

	for _, check := range checks {
		sev := severity(check.Status)
		if sev > severity(status) {
			status = check.Status
		}
		points += scoreContribution(check.Status)
	}

	score := baseScore(status) + min(points, 20)
	if status == model.StatusOK {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return model.Overall{
		Status:  status,
		Score:   score,
		Summary: summary(status),
	}
}

func severity(status model.Status) int {
	switch status {
	case model.StatusHigh:
		return 3
	case model.StatusWarning:
		return 2
	case model.StatusNotice:
		return 1
	default:
		return 0
	}
}

func baseScore(status model.Status) int {
	switch status {
	case model.StatusHigh:
		return 75
	case model.StatusWarning:
		return 50
	case model.StatusNotice:
		return 25
	default:
		return 0
	}
}

func scoreContribution(status model.Status) int {
	switch status {
	case model.StatusHigh:
		return 8
	case model.StatusWarning:
		return 5
	case model.StatusNotice:
		return 2
	default:
		return 0
	}
}

func summary(status model.Status) string {
	switch status {
	case model.StatusHigh:
		return "High-risk Claude environment signals found"
	case model.StatusWarning:
		return "Claude environment signals need review"
	case model.StatusNotice:
		return "Claude environment has informational notices"
	default:
		return "Claude environment looks clean"
	}
}
