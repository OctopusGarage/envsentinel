package checks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestEvaluateBrowser_ParsesValidReport(t *testing.T) {
	dir := t.TempDir()
	script := `
console.log(JSON.stringify({
  isChinaUser: true,
  score: 0.85,
  threshold: 0.55,
  confidence: 'high',
  contradictions: [],
  signals: [
    { name: 'language', weight: 2, hit: true, unknown: false, value: {}, confidence: 'medium' },
    { name: 'timeZone', weight: 4, hit: true, unknown: false, value: {}, confidence: 'high' }
  ]
}));
`
	if err := os.WriteFile(filepath.Join(dir, "runner.mjs"), []byte(script), 0644); err != nil {
		t.Fatal(err)
	}

	result := EvaluateBrowser(dir)
	if result.ID != "browser" {
		t.Fatalf("unexpected ID: %s", result.ID)
	}
	if result.Status != model.StatusHigh {
		t.Fatalf("expected high status, got %s", result.Status)
	}
	if result.Summary == "" {
		t.Fatal("expected non-empty summary")
	}
	if len(result.Evidence) == 0 {
		t.Fatal("expected evidence")
	}
}

func TestEvaluateBrowser_NotChina(t *testing.T) {
	dir := t.TempDir()
	script := `
console.log(JSON.stringify({
  isChinaUser: false,
  score: 0.2,
  threshold: 0.55,
  confidence: 'low',
  contradictions: [],
  signals: []
}));
`
	if err := os.WriteFile(filepath.Join(dir, "runner.mjs"), []byte(script), 0644); err != nil {
		t.Fatal(err)
	}

	result := EvaluateBrowser(dir)
	if result.Status != model.StatusOK {
		t.Fatalf("expected ok status, got %s", result.Status)
	}
}

func TestEvaluateBrowser_MissingDir(t *testing.T) {
	result := EvaluateBrowser("/nonexistent/path/that/should/not/exist")
	if result.Status != model.StatusNotice {
		t.Fatalf("expected notice status, got %s", result.Status)
	}
	if result.Summary == "" {
		t.Fatal("expected non-empty summary")
	}
}

func TestEvaluateBrowser_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	script := `console.log('not json');`
	if err := os.WriteFile(filepath.Join(dir, "runner.mjs"), []byte(script), 0644); err != nil {
		t.Fatal(err)
	}

	result := EvaluateBrowser(dir)
	if result.Status != model.StatusNotice {
		t.Fatalf("expected notice status, got %s", result.Status)
	}
}

func TestDefaultBrowserDetectorDir(t *testing.T) {
	if got := DefaultBrowserDetectorDir(); got != "web/browser-detector" {
		t.Fatalf("unexpected default dir: %s", got)
	}
}
