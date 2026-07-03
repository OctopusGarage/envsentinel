package redact

import (
	"strings"
	"testing"
)

func TestLineRedactsTokenLikeAssignments(t *testing.T) {
	got := Line("ANTHROPIC_API_KEY=sk-ant-api03-abcdefghijklmnopqrstuvwxyz1234567890")

	if got == "ANTHROPIC_API_KEY=sk-ant-api03-abcdefghijklmnopqrstuvwxyz1234567890" {
		t.Fatalf("Line did not redact token assignment")
	}
	if got != "ANTHROPIC_API_KEY=<redacted>" {
		t.Fatalf("Line = %q", got)
	}
}

func TestLineRedactsAuthorizationHeader(t *testing.T) {
	got := Line("Authorization: Bearer abcdefghijklmnopqrstuvwxyz1234567890")

	if got != "Authorization: <redacted>" {
		t.Fatalf("Line = %q", got)
	}
}

func TestLineRedactsEmbeddedSensitiveAssignments(t *testing.T) {
	got := Line("alias c=\"ANTHROPIC_AUTH_TOKEN=sk-cp-abcdefghijklmnopqrstuvwxyz1234567890 claude\"")

	if strings.Contains(got, "sk-cp-abcdefghijklmnopqrstuvwxyz1234567890") {
		t.Fatalf("Line leaked embedded token: %q", got)
	}
	if !strings.Contains(got, "ANTHROPIC_AUTH_TOKEN=<redacted>") {
		t.Fatalf("Line did not preserve redacted key: %q", got)
	}
}

func TestValueRedactsLongSecretLikeString(t *testing.T) {
	got := Value("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	if got != "<redacted>" {
		t.Fatalf("Value = %q", got)
	}
}

func TestValueKeepsSafeProxyURLReadable(t *testing.T) {
	raw := "http://127.0.0.1:7890"

	if got := Value(raw); got != raw {
		t.Fatalf("Value(%q) = %q", raw, got)
	}
}

func TestValueRedactsProxyURLPassword(t *testing.T) {
	got := Value("http://user:pass@example.com:7890")

	if strings.Contains(got, "pass") {
		t.Fatalf("Value leaked password: %q", got)
	}
	if got != "http://user:%3Credacted%3E@example.com:7890" {
		t.Fatalf("Value = %q", got)
	}
}

func TestValueRedactsSensitiveQueryValues(t *testing.T) {
	got := Value("https://proxy.example/path?token=secret-value&region=jp")

	if strings.Contains(got, "secret-value") {
		t.Fatalf("Value leaked query token: %q", got)
	}
	if !strings.Contains(got, "token=%3Credacted%3E") {
		t.Fatalf("Value did not redact query token: %q", got)
	}
}
