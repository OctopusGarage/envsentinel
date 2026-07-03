package redact

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	sensitiveKeyPattern = regexp.MustCompile(`(?i)(api[_-]?key|token|secret|password|authorization)`)
	embeddedAssignment  = regexp.MustCompile(`(?i)([A-Z0-9_]*(?:API[_-]?KEY|TOKEN|SECRET|PASSWORD|AUTHORIZATION)[A-Z0-9_]*=)([^\s"']+)`)
	longSecretPattern   = regexp.MustCompile(`^[A-Za-z0-9_\-]{40,}$`)
)

func Line(raw string) string {
	line := strings.TrimSpace(raw)
	if line == "" {
		return raw
	}

	if key, _, ok := strings.Cut(line, "="); ok && sensitiveKeyPattern.MatchString(key) {
		return strings.TrimSpace(key) + "=<redacted>"
	}
	if key, _, ok := strings.Cut(line, ":"); ok && sensitiveKeyPattern.MatchString(key) {
		return strings.TrimSpace(key) + ": <redacted>"
	}

	line = embeddedAssignment.ReplaceAllString(line, "${1}<redacted>")
	return Value(line)
}

func Value(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return raw
	}
	if isSafeDiagnosticValue(value) {
		return raw
	}
	if redacted, ok := redactURL(value); ok {
		return redacted
	}
	if longSecretPattern.MatchString(value) {
		return "<redacted>"
	}
	return raw
}

func redactURL(value string) (string, bool) {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", false
	}
	changed := false
	if parsed.User != nil {
		username := parsed.User.Username()
		if _, hasPassword := parsed.User.Password(); hasPassword {
			parsed.User = url.UserPassword(username, "<redacted>")
		} else {
			parsed.User = url.User("<redacted>")
		}
		changed = true
	}
	query := parsed.Query()
	for key, values := range query {
		if !sensitiveKeyPattern.MatchString(key) {
			continue
		}
		for i := range values {
			values[i] = "<redacted>"
		}
		query[key] = values
		changed = true
	}
	if !changed {
		return "", false
	}
	parsed.RawQuery = query.Encode()
	return parsed.String(), true
}

func isSafeDiagnosticValue(value string) bool {
	lower := strings.ToLower(value)
	return strings.HasPrefix(lower, "http://127.0.0.1:") ||
		strings.HasPrefix(lower, "https://127.0.0.1:") ||
		strings.HasPrefix(lower, "socks5://127.0.0.1:") ||
		strings.HasPrefix(lower, "http://localhost:") ||
		strings.HasPrefix(lower, "https://localhost:") ||
		strings.HasPrefix(lower, "socks5://localhost:")
}
