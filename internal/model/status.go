package model

// Severity returns a numeric severity for a status, useful for comparisons.
// High=3, Warning=2, Notice=1, OK=0.
func Severity(status Status) int {
	switch status {
	case StatusHigh:
		return 3
	case StatusWarning:
		return 2
	case StatusNotice:
		return 1
	default:
		return 0
	}
}
