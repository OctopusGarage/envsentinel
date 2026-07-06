package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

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
