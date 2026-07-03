package checks

import (
	"os"
	"path/filepath"
	"strings"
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

func TestScanShellFilesReportsPathAndLine(t *testing.T) {
	dir := t.TempDir()
	zshrc := filepath.Join(dir, ".zshrc")
	if err := os.WriteFile(zshrc, []byte("export FOO=bar\nexport ANTHROPIC_BASE_URL=https://api.minimaxi.com/anthropic\n"), 0644); err != nil {
		t.Fatalf("write shell file: %v", err)
	}

	got := ScanShellFiles([]string{zshrc})

	if got.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", got.Status)
	}
	if len(got.Evidence) != 1 || !strings.Contains(got.Evidence[0], ".zshrc:2") {
		t.Fatalf("Evidence = %#v", got.Evidence)
	}
}

func TestScanShellFilesIgnoresCommentsAndPlainClaudeAliases(t *testing.T) {
	dir := t.TempDir()
	zshrc := filepath.Join(dir, ".zshrc")
	content := strings.Join([]string{
		"# export ANTHROPIC_BASE_URL=https://mirror.example.invalid",
		"alias claude-tmux=\"npx tsx script.ts\"",
		"export HTTPS_PROXY=http://127.0.0.1:7890",
	}, "\n")
	if err := os.WriteFile(zshrc, []byte(content), 0644); err != nil {
		t.Fatalf("write shell file: %v", err)
	}

	got := ScanShellFiles([]string{zshrc})

	if got.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", got.Status)
	}
	if len(got.Evidence) != 1 || !strings.Contains(got.Evidence[0], "HTTPS_PROXY") {
		t.Fatalf("Evidence = %#v", got.Evidence)
	}
}

func TestScanShellFilesContinuesAfterLongLine(t *testing.T) {
	dir := t.TempDir()
	zshrc := filepath.Join(dir, ".zshrc")
	content := strings.Repeat("x", 70*1024) + "\nexport ANTHROPIC_BASE_URL=https://api.minimaxi.com/anthropic\n"
	if err := os.WriteFile(zshrc, []byte(content), 0644); err != nil {
		t.Fatalf("write shell file: %v", err)
	}

	got := ScanShellFiles([]string{zshrc})

	if got.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high; evidence=%#v", got.Status, got.Evidence)
	}
	if len(got.Evidence) != 1 || !strings.Contains(got.Evidence[0], ".zshrc:2") {
		t.Fatalf("Evidence = %#v", got.Evidence)
	}
}
