package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestTerminalRendersHighSignalSummary(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall: model.Overall{
			Status:  model.StatusHigh,
			Score:   83,
			Summary: "High-risk Claude environment signals found",
		},
		Checks: []model.CheckResult{
			{Title: "Env Vars", Status: model.StatusHigh, Summary: "ANTHROPIC_BASE_URL is set"},
		},
	}

	got := Terminal(rep, Options{})

	for _, want := range []string{"Env Sentinel", "China Signal", "Env Vars", "HIGH", "Next"} {
		if !strings.Contains(got, want) {
			t.Fatalf("Terminal output missing %q:\n%s", want, got)
		}
	}
}

func TestTerminalHidesOKRowsByDefaultAndShowsUsefulClearNextAction(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		DurationMS:  1800,
		Overall: model.Overall{
			Status:  model.StatusNotice,
			Score:   29,
			Summary: "Claude environment has informational notices",
		},
		Checks: []model.CheckResult{
			{Title: "Timezone", Status: model.StatusOK, Summary: "Asia/Tokyo"},
			{Title: "Git", Status: model.StatusNotice, Summary: "proxy configuration found, no China signal", Evidence: []string{"http.proxy=http://127.0.0.1:7890", "https.proxy=http://127.0.0.1:7890"}},
			{Title: "Network", Status: model.StatusOK, Summary: "JP"},
		},
	}

	got := Terminal(rep, Options{})

	if strings.Contains(got, "Timezone") {
		t.Fatalf("default output should hide OK rows:\n%s", got)
	}
	if strings.Contains(got, "Score 29") {
		t.Fatalf("default output should not show numeric score:\n%s", got)
	}
	if !strings.Contains(got, "2 clean") || !strings.Contains(got, "1 notice") {
		t.Fatalf("default output should show compact counts:\n%s", got)
	}
	if !strings.Contains(got, "1.8s") {
		t.Fatalf("default output should show elapsed time:\n%s", got)
	}
	if !strings.Contains(got, "Git Proxy") || !strings.Contains(got, "localhost:7890") {
		t.Fatalf("default output should condense localhost git proxy:\n%s", got)
	}
	if strings.Contains(got, "http.proxy") {
		t.Fatalf("default output should not expand git proxy keys:\n%s", got)
	}
	if !strings.Contains(got, "No China-related signals found") {
		t.Fatalf("clear output should say no China signals:\n%s", got)
	}
	if strings.Contains(got, "\nClear\n") {
		t.Fatalf("default output should not repeat a Clear section heading:\n%s", got)
	}
	if !strings.Contains(got, "Verified  2 checks clean · network JP") {
		t.Fatalf("default output should include compact verified/network summary:\n%s", got)
	}
	if strings.Contains(got, "Review HIGH and WARNING") {
		t.Fatalf("clear output should not reference missing high/warning rows:\n%s", got)
	}
	if !strings.Contains(got, "Next  No action needed. Use --verbose for details.") {
		t.Fatalf("next action should be single-line and concrete:\n%s", got)
	}
}

func TestTerminalVerboseShowsOKRows(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall:     model.Overall{Status: model.StatusOK, Score: 0},
		Checks: []model.CheckResult{
			{Title: "Timezone", Status: model.StatusOK, Summary: "Asia/Tokyo", Evidence: []string{"Asia/Tokyo"}, DurationMS: 12},
			{Title: "Env Vars", Status: model.StatusOK, Summary: "no proxy or Claude base URL variables found"},
			{Title: "Claude Config", Status: model.StatusOK, Summary: "no proxy or base URL settings found"},
			{Title: "Network", Status: model.StatusOK, Summary: "JP · AS3258 xTom Japan Corporation", Evidence: []string{"194.50.154.23", "JP", "Tokyo"}},
		},
	}

	got := Terminal(rep, Options{Verbose: true})

	if !strings.Contains(got, "Timezone") || !strings.Contains(got, "Asia/Tokyo") {
		t.Fatalf("verbose output should show OK rows and evidence:\n%s", got)
	}
	if !strings.Contains(got, "12ms") {
		t.Fatalf("verbose output should show per-check duration:\n%s", got)
	}
	if !strings.Contains(got, "Env Vars       OK    clean") {
		t.Fatalf("verbose output should shorten generic OK summaries:\n%s", got)
	}
	if !strings.Contains(got, "Claude Config  OK    clean") {
		t.Fatalf("verbose output should shorten Claude config OK summary:\n%s", got)
	}
	if !strings.Contains(got, "Network        OK    JP · AS3258 xTom Japan Corporation") {
		t.Fatalf("verbose output should preserve network context:\n%s", got)
	}
}

func TestTerminalExplainShowsRules(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall:     model.Overall{Status: model.StatusOK, Score: 0},
		Checks: []model.CheckResult{
			{ID: "timezone", Title: "Timezone", Status: model.StatusOK, Summary: "Asia/Tokyo", Evidence: []string{"Asia/Tokyo"}},
			{ID: "network", Title: "Network", Status: model.StatusOK, Summary: "JP · AS3258 xTom Japan Corporation"},
		},
	}

	got := Terminal(rep, Options{Verbose: true, Explain: true})

	if !strings.Contains(got, "Rule") {
		t.Fatalf("explain output should include rules:\n%s", got)
	}
	if !strings.Contains(got, "Asia/Shanghai") || !strings.Contains(got, "Asia/Urumqi") {
		t.Fatalf("timezone rule should explain mainland China timezone signals:\n%s", got)
	}
	if !strings.Contains(got, "CN is a China network signal") {
		t.Fatalf("network rule should explain China network signal:\n%s", got)
	}
}

func TestTerminalColorIsOptional(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall:     model.Overall{Status: model.StatusOK, Score: 0},
		Checks:      []model.CheckResult{{Title: "Timezone", Status: model.StatusOK, Summary: "Asia/Tokyo"}},
	}

	plain := Terminal(rep, Options{})
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("plain output should not contain ANSI escapes:\n%s", plain)
	}

	colored := Terminal(rep, Options{Color: true})
	if !strings.Contains(colored, "\x1b[") {
		t.Fatalf("color output should contain ANSI escapes:\n%s", colored)
	}
}

func TestTerminalDefaultRendersNetworkSelfCheckLinks(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall:     model.Overall{Status: model.StatusOK},
		Checks: []model.CheckResult{
			{ID: "timezone", Title: "Timezone", Status: model.StatusOK, Summary: "Asia/Tokyo", Evidence: []string{"Asia/Tokyo"}},
			{ID: "network", Title: "Network", Status: model.StatusOK, Summary: "JP · AS123", Evidence: []string{"203.0.113.42", "JP"}},
		},
	}

	got := Terminal(rep, Options{})

	for _, want := range []string{
		"ping0.cc",
		"https://ping0.cc",
		"scamalytics.com/ip/203.0.113.42",
		"https://scamalytics.com/ip/203.0.113.42",
		"abuseipdb.com/check/203.0.113.42",
		"https://www.abuseipdb.com/check/203.0.113.42",
		"browserleaks.com/webrtc",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("default output missing %q:\n%s", want, got)
		}
	}
}

func TestTerminalDefaultHidesNetworkSelfCheckWhenIPMissing(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall:     model.Overall{Status: model.StatusOK},
		Checks: []model.CheckResult{
			{ID: "network", Title: "Network", Status: model.StatusNotice, Summary: "network exit check skipped"},
		},
	}

	got := Terminal(rep, Options{})

	for _, unwanted := range []string{"ping0.cc", "scamalytics.com", "abuseipdb.com", "browserleaks.com"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("default output should not show self-check URLs when no IP is known (got %q):\n%s", unwanted, got)
		}
	}
}

func TestTerminalVerboseRendersNetworkSelfCheckLinks(t *testing.T) {
	rep := model.Report{
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall:     model.Overall{Status: model.StatusOK},
		Checks: []model.CheckResult{
			{ID: "network", Title: "Network", Status: model.StatusOK, Summary: "US · AS123", Evidence: []string{"198.51.100.7", "US"}},
		},
	}

	got := Terminal(rep, Options{Verbose: true})

	for _, want := range []string{
		"https://ping0.cc",
		"https://scamalytics.com/ip/198.51.100.7",
		"https://www.abuseipdb.com/check/198.51.100.7",
		"browserleaks.com/webrtc",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("verbose output missing %q:\n%s", want, got)
		}
	}
}

func TestJSONRendersValidReport(t *testing.T) {
	rep := model.Report{
		Version:     "0.1.0",
		GeneratedAt: time.Unix(0, 0).UTC(),
		Overall:     model.Overall{Status: model.StatusOK, Score: 0},
		Checks:      []model.CheckResult{{ID: "timezone", Status: model.StatusOK}},
	}

	got, err := JSON(rep)
	if err != nil {
		t.Fatalf("JSON returned error: %v", err)
	}

	var decoded model.Report
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, got)
	}
	if decoded.Version != "0.1.0" {
		t.Fatalf("Version = %q", decoded.Version)
	}
}
