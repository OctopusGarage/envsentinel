package fix

import (
	"strings"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestPlanSuggestsGitProxyUnset(t *testing.T) {
	rep := model.Report{Checks: []model.CheckResult{
		{ID: "git", Title: "Git", Status: model.StatusNotice, Evidence: []string{
			"http.proxy=http://127.0.0.1:7890",
			"https.proxy=http://127.0.0.1:7890",
		}},
	}}

	actions := Plan(rep)

	if len(actions) != 2 {
		t.Fatalf("len(actions) = %d, want 2: %#v", len(actions), actions)
	}
	if actions[0].Command != "git config --global --unset http.proxy" {
		t.Fatalf("first command = %q", actions[0].Command)
	}
}

func TestPlanSuggestsClaudeSettingsReview(t *testing.T) {
	rep := model.Report{Checks: []model.CheckResult{
		{ID: "claude_config", Title: "Claude Config", Status: model.StatusHigh, Evidence: []string{
			"env.ANTHROPIC_BASE_URL=https://api.minimaxi.com/anthropic",
		}},
	}}

	actions := Plan(rep)

	if len(actions) != 1 {
		t.Fatalf("len(actions) = %d, want 1", len(actions))
	}
	if !strings.Contains(actions[0].Description, "settings.json") {
		t.Fatalf("description = %q", actions[0].Description)
	}
}

func TestRenderDryRunEmpty(t *testing.T) {
	out := RenderDryRun(nil)

	if !strings.Contains(out, "No fixable actions") {
		t.Fatalf("output = %q", out)
	}
}
