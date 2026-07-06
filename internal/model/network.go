package model

import "strings"

// NetworkCountry extracts the two-letter exit country from a network check result.
func NetworkCountry(check CheckResult) string {
	if len(check.Evidence) >= 2 && len(check.Evidence[1]) == 2 {
		return check.Evidence[1]
	}
	if check.Summary == "" {
		return ""
	}
	country, _, _ := strings.Cut(check.Summary, " ")
	country = strings.Trim(country, " ·")
	if len(country) == 2 {
		return country
	}
	return ""
}

// NetworkOrg extracts the ASN/organization name from a network check result.
func NetworkOrg(check CheckResult) string {
	if len(check.Evidence) >= 5 {
		return check.Evidence[4]
	}
	if strings.Contains(check.Summary, " · ") {
		_, org, ok := strings.Cut(check.Summary, " · ")
		if ok {
			org, _, _ = strings.Cut(org, " · cached")
			return strings.TrimSpace(org)
		}
	}
	return ""
}
