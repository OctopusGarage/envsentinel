package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/checks"
	"github.com/OctopusGarage/envsentinel/internal/model"
)

func runWithWriter(args []string, stdout *bytes.Buffer) (int, error) {
	var stderr bytes.Buffer
	code := Run(args, stdout, &stderr)
	if code == 2 && stderr.Len() > 0 {
		return code, os.ErrInvalid
	}
	return code, nil
}

func TestShouldUseJSONOutputForceFlag(t *testing.T) {
	if !shouldUseJSONOutput(true, nil) {
		t.Fatalf("expected forced JSON output")
	}
}

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	code, err := runWithWriter([]string{"--version"}, &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "envsentinel 0.1.0") {
		t.Fatalf("version output = %q", out.String())
	}
}

func TestRunVersionUsesInjectedVersion(t *testing.T) {
	old := checks.Version
	checks.Version = "9.9.9-test"
	defer func() { checks.Version = old }()

	var out bytes.Buffer
	code, err := runWithWriter([]string{"--version"}, &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "envsentinel 9.9.9-test") {
		t.Fatalf("version output = %q", out.String())
	}
}

func TestRunConfigPath(t *testing.T) {
	var out bytes.Buffer
	code, err := runWithWriter([]string{"config", "path"}, &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), ".config/envsentinel/config.json") {
		t.Fatalf("config path output = %q", out.String())
	}
}

func TestRunCompletionZsh(t *testing.T) {
	var out bytes.Buffer
	code, err := runWithWriter([]string{"completion", "zsh"}, &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	got := out.String()
	for _, want := range []string{"#compdef envsentinel", "analyse", "--explain", "--dry-run"} {
		if !strings.Contains(got, want) {
			t.Fatalf("completion output missing %q:\n%s", want, got)
		}
	}
}

func TestRunCompletionInstallZshWritesFile(t *testing.T) {
	path := t.TempDir() + "/_envsentinel"

	var out bytes.Buffer
	code, err := runWithWriter([]string{"completion", "install", "zsh", "--path", path}, &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read installed completion: %v", err)
	}
	if !strings.Contains(string(data), "#compdef envsentinel") {
		t.Fatalf("installed completion missing compdef:\n%s", string(data))
	}
	if !strings.Contains(out.String(), "Installed") {
		t.Fatalf("install output = %q", out.String())
	}
}

func TestInstallZshCompletionCanUpdateZshrc(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/.zfunc/_envsentinel"
	zshrc := dir + "/.zshrc"
	if err := os.WriteFile(zshrc, []byte("autoload -Uz compinit && compinit\n"), 0600); err != nil {
		t.Fatalf("write zshrc: %v", err)
	}

	if err := installZshCompletion(path, zshrc, true); err != nil {
		t.Fatalf("installZshCompletion returned error: %v", err)
	}
	data, err := os.ReadFile(zshrc)
	if err != nil {
		t.Fatalf("read zshrc: %v", err)
	}
	got := string(data)
	if !strings.Contains(got, "fpath=(") || !strings.Contains(got, ".zfunc") {
		t.Fatalf("zshrc missing fpath update:\n%s", got)
	}
	if strings.Index(got, "fpath=(") > strings.Index(got, "compinit") {
		t.Fatalf("fpath update should appear before compinit:\n%s", got)
	}
}

func TestInstallZshCompletionAddsCustomPathEvenWhenDefaultPathExists(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/custom/_envsentinel"
	zshrc := dir + "/.zshrc"
	content := "fpath=(~/.zfunc $fpath)\nautoload -Uz compinit && compinit\n"
	if err := os.WriteFile(zshrc, []byte(content), 0600); err != nil {
		t.Fatalf("write zshrc: %v", err)
	}

	if err := installZshCompletion(path, zshrc, true); err != nil {
		t.Fatalf("installZshCompletion returned error: %v", err)
	}
	data, err := os.ReadFile(zshrc)
	if err != nil {
		t.Fatalf("read zshrc: %v", err)
	}
	if !strings.Contains(string(data), dir+"/custom") {
		t.Fatalf("zshrc missing custom completion path:\n%s", string(data))
	}
}

func TestEnsureZshCompletionPathKeepsDistinctBackups(t *testing.T) {
	dir := t.TempDir()
	zshrc := dir + "/.zshrc"
	if err := os.WriteFile(zshrc, []byte("autoload -Uz compinit && compinit\n"), 0600); err != nil {
		t.Fatalf("write zshrc: %v", err)
	}

	if err := ensureZshCompletionPath(zshrc, dir+"/first"); err != nil {
		t.Fatalf("first ensureZshCompletionPath returned error: %v", err)
	}
	if err := ensureZshCompletionPath(zshrc, dir+"/second"); err != nil {
		t.Fatalf("second ensureZshCompletionPath returned error: %v", err)
	}
	matches, err := filepath.Glob(zshrc + ".bak.envsentinel.*")
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("backup count = %d, want 2: %#v", len(matches), matches)
	}
}

func TestDoctorCompletionDetectsMissingFpath(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/.zfunc/_envsentinel"
	zshrc := dir + "/.zshrc"
	if err := os.MkdirAll(dir+"/.zfunc", 0700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte("#compdef envsentinel\n"), 0644); err != nil {
		t.Fatalf("write completion: %v", err)
	}
	if err := os.WriteFile(zshrc, []byte("autoload -Uz compinit && compinit\n"), 0600); err != nil {
		t.Fatalf("write zshrc: %v", err)
	}
	got := doctorCompletion(path, zshrc)
	if !strings.Contains(got, "fpath not configured") {
		t.Fatalf("doctorCompletion = %q", got)
	}
}

func TestRunDoctor(t *testing.T) {
	var out bytes.Buffer
	code, err := runWithWriter([]string{"doctor"}, &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	got := out.String()
	for _, want := range []string{"Env Sentinel Doctor", "Binary", "Config", "Completion"} {
		if !strings.Contains(got, want) {
			t.Fatalf("doctor output missing %q:\n%s", want, got)
		}
	}
}

func TestRunRules(t *testing.T) {
	var out bytes.Buffer
	code, err := runWithWriter([]string{"rules"}, &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	got := out.String()
	for _, want := range []string{"China Signal Rules", "Asia/Shanghai", "aliyun"} {
		if !strings.Contains(got, want) {
			t.Fatalf("rules output missing %q:\n%s", want, got)
		}
	}
}

func TestRenderInspectShell(t *testing.T) {
	rep := model.Report{Checks: []model.CheckResult{
		{ID: "timezone", Title: "Timezone", Status: model.StatusOK, Summary: "Asia/Tokyo"},
		{ID: "shell_files", Title: "Shell Files", Status: model.StatusOK, Summary: "clean"},
		{ID: "network", Title: "Network", Status: model.StatusOK, Summary: "JP"},
	}}
	got, err := renderInspect(rep, "shell")
	if err != nil {
		t.Fatalf("renderInspect returned error: %v", err)
	}
	if !strings.Contains(got, "Inspect Shell") {
		t.Fatalf("inspect output missing title:\n%s", got)
	}
	if !strings.Contains(got, "Timezone") || !strings.Contains(got, "Shell Files") {
		t.Fatalf("inspect output missing shell checks:\n%s", got)
	}
	if strings.Contains(got, "Network") {
		t.Fatalf("inspect shell should not include network:\n%s", got)
	}
}

func TestRenderInspectDevice(t *testing.T) {
	rep := model.Report{Checks: []model.CheckResult{
		{ID: "device", Title: "Device", Status: model.StatusOK, Summary: "clean"},
		{ID: "network", Title: "Network", Status: model.StatusOK, Summary: "JP"},
	}}
	got, err := renderInspect(rep, "device")
	if err != nil {
		t.Fatalf("renderInspect returned error: %v", err)
	}
	if !strings.Contains(got, "Inspect Device") || !strings.Contains(got, "Device") {
		t.Fatalf("inspect output missing device check:\n%s", got)
	}
	if strings.Contains(got, "Network") {
		t.Fatalf("inspect device should not include network:\n%s", got)
	}
}

func TestRenderInspectNetworkIncludesConsistency(t *testing.T) {
	rep := model.Report{Checks: []model.CheckResult{
		{ID: "network", Title: "Network", Status: model.StatusOK, Summary: "JP"},
		{ID: "network_consistency", Title: "Network Consistency", Status: model.StatusNotice, Summary: "hosting-like ASN"},
		{ID: "device", Title: "Device", Status: model.StatusOK, Summary: "clean"},
	}}
	got, err := renderInspect(rep, "network")
	if err != nil {
		t.Fatalf("renderInspect returned error: %v", err)
	}
	if !strings.Contains(got, "Network Consistency") {
		t.Fatalf("inspect network missing consistency check:\n%s", got)
	}
	if strings.Contains(got, "Device") {
		t.Fatalf("inspect network should not include device:\n%s", got)
	}
}

func TestRenderInspectUnknownSection(t *testing.T) {
	if _, err := renderInspect(model.Report{}, "billing"); err == nil {
		t.Fatalf("expected unknown inspect section error")
	}
}

func TestInspectStatusForSectionIgnoresOtherChecks(t *testing.T) {
	rep := model.Report{Checks: []model.CheckResult{
		{ID: "shell_files", Status: model.StatusOK},
		{ID: "network", Status: model.StatusHigh},
	}}
	if got := inspectStatusForSection(rep, "shell"); got != model.StatusOK {
		t.Fatalf("inspectStatusForSection(shell) = %q, want ok", got)
	}
}

func TestShouldUseJSONOutputPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer reader.Close()
	defer writer.Close()

	if !shouldUseJSONOutput(false, writer) {
		t.Fatalf("expected pipe stdout to use JSON")
	}
}

func TestQuietLabel(t *testing.T) {
	tests := []struct {
		status model.Status
		want   string
	}{
		{status: model.StatusOK, want: "clear"},
		{status: model.StatusNotice, want: "clear"},
		{status: model.StatusWarning, want: "review"},
		{status: model.StatusHigh, want: "high"},
	}

	for _, tt := range tests {
		if got := quietLabel(tt.status); got != tt.want {
			t.Fatalf("quietLabel(%q) = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestExitCodeForStatus(t *testing.T) {
	if got := exitCodeForStatus(model.StatusNotice); got != 0 {
		t.Fatalf("notice exit code = %d, want 0", got)
	}
	if got := exitCodeForStatus(model.StatusWarning); got != 1 {
		t.Fatalf("warning exit code = %d, want 1", got)
	}
	if got := exitCodeForStatus(model.StatusHigh); got != 1 {
		t.Fatalf("high exit code = %d, want 1", got)
	}
}
