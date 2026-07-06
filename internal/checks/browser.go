package checks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

// BrowserReport mirrors the JSON emitted by web/browser-detector/runner.mjs.
type BrowserReport struct {
	IsChinaUser    bool             `json:"isChinaUser"`
	Score          float64          `json:"score"`
	Threshold      float64          `json:"threshold"`
	Confidence     string           `json:"confidence"`
	Contradictions []string         `json:"contradictions"`
	Signals        []BrowserSignal  `json:"signals"`
}

type BrowserSignal struct {
	Name       string      `json:"name"`
	Weight     int         `json:"weight"`
	Hit        bool        `json:"hit"`
	Unknown    bool        `json:"unknown"`
	Value      interface{} `json:"value"`
	Confidence string      `json:"confidence"`
}

// DefaultBrowserDetectorDir returns the conventional detector location
// relative to the current working directory when running from the source tree.
func DefaultBrowserDetectorDir() string {
	return "web/browser-detector"
}

// EvaluateBrowser runs the headless browser detector if available.
// It returns a notice (not an error) when Node or the detector files are missing.
func EvaluateBrowser(browserDir string) model.CheckResult {
	result := model.CheckResult{
		ID:      "browser",
		Title:   "Browser signals",
		Status:  model.StatusOK,
		Summary: "Browser detector not available",
	}

	if browserDir == "" {
		browserDir = DefaultBrowserDetectorDir()
	}

	if _, err := exec.LookPath("node"); err != nil {
		result.Status = model.StatusNotice
		result.Summary = "Node.js not found in PATH; browser check skipped"
		result.Recommendation = "Install Node.js to enable the browser detector"
		return result
	}

	runnerPath := filepath.Join(browserDir, "runner.mjs")
	if _, err := os.Stat(runnerPath); err != nil {
		result.Status = model.StatusNotice
		result.Summary = fmt.Sprintf("Browser detector not found at %s", browserDir)
		result.Recommendation = "Run from the envsentinel source tree or pass --browser-dir"
		return result
	}

	cmd := exec.Command("node", "runner.mjs", "--async")
	cmd.Dir = browserDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		result.Status = model.StatusNotice
		result.Summary = fmt.Sprintf("Browser detector failed: %v", err)
		result.Evidence = append(result.Evidence, strings.TrimSpace(string(out)))
		result.Recommendation = "Ensure Playwright browsers are installed (npx playwright install chromium)"
		return result
	}

	var report BrowserReport
	if err := json.Unmarshal(out, &report); err != nil {
		result.Status = model.StatusNotice
		result.Summary = "Browser detector returned invalid JSON"
		result.Evidence = append(result.Evidence, strings.TrimSpace(string(out)))
		return result
	}

	result.Summary = fmt.Sprintf("score=%.2f threshold=%.2f confidence=%s", report.Score, report.Threshold, report.Confidence)

	for _, s := range report.Signals {
		label := "no"
		if s.Hit {
			label = "yes"
		} else if s.Unknown {
			label = "unknown"
		}
		result.Evidence = append(result.Evidence, fmt.Sprintf("%s: %s (weight=%d, confidence=%s)", s.Name, label, s.Weight, s.Confidence))
	}

	if report.IsChinaUser {
		result.Status = model.StatusWarning
		if report.Score >= 0.8 && report.Confidence == "high" {
			result.Status = model.StatusHigh
		}
		result.Recommendation = "Browser profile strongly suggests a China-region context"
	} else if len(report.Contradictions) > 0 {
		result.Status = model.StatusNotice
		result.Recommendation = fmt.Sprintf("Contradictory browser signals: %s", strings.Join(report.Contradictions, ", "))
	}

	return result
}
