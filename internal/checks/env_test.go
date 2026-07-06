package checks

import (
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestEvaluateEnvVarsFindsProxyAndAnthropicBaseURL(t *testing.T) {
	env := []string{
		"PATH=/usr/bin",
		"HTTPS_PROXY=http://127.0.0.1:7890",
		"ANTHROPIC_BASE_URL=https://api.minimaxi.com/anthropic",
	}

	got := EvaluateEnvVars(env)

	if got.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", got.Status)
	}
	if len(got.Evidence) != 2 {
		t.Fatalf("Evidence len = %d, want 2: %#v", len(got.Evidence), got.Evidence)
	}
}

func TestEvaluateEnvVarsLocalhostProxyIsNotice(t *testing.T) {
	env := []string{
		"HTTPS_PROXY=http://127.0.0.1:7890",
	}

	got := EvaluateEnvVars(env)

	if got.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", got.Status)
	}
}

func TestEvaluateEnvVarsNonChinaBaseURLIsWarning(t *testing.T) {
	env := []string{
		"ANTHROPIC_BASE_URL=https://mirror.example.invalid",
	}

	got := EvaluateEnvVars(env)

	if got.Status != model.StatusWarning {
		t.Fatalf("Status = %q, want warning", got.Status)
	}
}

func TestEvaluateEnvVarsClean(t *testing.T) {
	got := EvaluateEnvVars([]string{"PATH=/usr/bin", "HOME=/Users/test"})

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok", got.Status)
	}
}
