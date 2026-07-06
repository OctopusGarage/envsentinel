package report

// ruleText returns a short explanation for a check ID when --explain is used.
func ruleText(id string) string {
	switch id {
	case "timezone":
		return "Only Asia/Shanghai and Asia/Urumqi are China timezone signals."
	case "system_proxy":
		return "Localhost proxy is informational; China provider/domain targets are high signals."
	case "device":
		return "Language, locale, input source, and device names are informational local exposure signals."
	case "env_vars":
		return "Proxy variables are informational unless they contain China-related endpoint terms."
	case "shell_files":
		return "Shell files are scanned for China domains/providers and Claude endpoint overrides."
	case "npm", "git", "brew":
		return "Tool proxy config is informational unless the value contains China-related provider or domain terms."
	case "claude_config":
		return "Claude settings are high only when custom endpoints/models contain China-related terms."
	case "network":
		return "CN is a China network signal; non-China exits are OK."
	case "network_consistency":
		return "DNS, timezone, and hosting-like ASN signals are checked for obvious local/exit inconsistency."
	case "browser":
		return "Browser fingerprint signals are informational unless multiple high-confidence signals agree."
	default:
		return ""
	}
}
