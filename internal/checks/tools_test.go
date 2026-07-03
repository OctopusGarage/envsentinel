package checks

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestEvaluateCommandValuesLocalhostProxyIsNotice(t *testing.T) {
	got := EvaluateCommandValues("npm", []CommandValue{
		{Name: "proxy", Value: "null"},
		{Name: "https-proxy", Value: "http://127.0.0.1:7890"},
	})

	if got.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", got.Status)
	}
}

func TestEvaluateCommandValuesChinaProxyIsHigh(t *testing.T) {
	got := EvaluateCommandValues("npm", []CommandValue{
		{Name: "registry", Value: "https://registry.npmmirror.com"},
		{Name: "https-proxy", Value: "https://proxy.aliyun.example"},
	})

	if got.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", got.Status)
	}
}

func TestEvaluateCommandValuesClean(t *testing.T) {
	got := EvaluateCommandValues("git", []CommandValue{
		{Name: "http.proxy", Value: ""},
		{Name: "https.proxy", Value: "null"},
	})

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok", got.Status)
	}
}

func TestEvaluateCommandValuesUnsetGitKeyIsClean(t *testing.T) {
	got := EvaluateCommandValues("git", []CommandValue{
		{Name: "http.proxy", Value: "", Err: errors.New("exit status 1")},
		{Name: "https.proxy", Value: "", Err: errors.New("exit status 1")},
	})

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok", got.Status)
	}
}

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

func TestCommandValueMissingToolIsNotice(t *testing.T) {
	got := CollectCommandValues("brew", func(name string, args ...string) (string, error) {
		return "", errors.New("executable file not found")
	}, []CommandSpec{{Name: "config"}})

	if len(got) != 1 || got[0].Value != "" || got[0].Err == nil {
		t.Fatalf("values = %#v", got)
	}
}
