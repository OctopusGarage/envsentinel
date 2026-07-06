package checks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestReadClaudeSettingsFlagsCustomBaseURL(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settings, []byte(`{"ANTHROPIC_BASE_URL":"https://api.minimaxi.com/anthropic"}`), 0644); err != nil {
		t.Fatalf("write settings: %v", err)
	}

	got := ReadClaudeSettings(settings)

	if got.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", got.Status)
	}
}

func TestReadClaudeSettingsNonChinaBaseURLIsWarning(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settings, []byte(`{"ANTHROPIC_BASE_URL":"https://mirror.example.invalid"}`), 0644); err != nil {
		t.Fatalf("write settings: %v", err)
	}

	got := ReadClaudeSettings(settings)

	if got.Status != model.StatusWarning {
		t.Fatalf("Status = %q, want warning", got.Status)
	}
}

func TestReadClaudeSettingsIgnoresPluginNames(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settings, []byte(`{"enabledPlugins":{"frontend-design@claude-plugins-official":true}}`), 0644); err != nil {
		t.Fatalf("write settings: %v", err)
	}

	got := ReadClaudeSettings(settings)

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok; evidence=%#v", got.Status, got.Evidence)
	}
}
