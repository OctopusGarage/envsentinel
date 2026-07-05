package checks

import (
	"strings"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestParseDNSResolversFromScutilOutput(t *testing.T) {
	raw := `
DNS configuration

resolver #1
  nameserver[0] : 223.5.5.5
  nameserver[1] : 8.8.8.8
resolver #2
  nameserver[0] : 223.5.5.5
`

	got := ParseDNSResolvers(raw)

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %#v", len(got), got)
	}
	if got[0] != "223.5.5.5" || got[1] != "8.8.8.8" {
		t.Fatalf("ParseDNSResolvers = %#v", got)
	}
}

func TestEvaluateNetworkConsistencyWarnsOnChinaDNSWithNonChinaExit(t *testing.T) {
	network := model.CheckResult{
		ID:       "network",
		Title:    "Network",
		Status:   model.StatusOK,
		Summary:  "US · AS15169 Google LLC",
		Evidence: []string{"203.0.113.10", "US", "California", "Los Angeles", "AS15169 Google LLC"},
	}

	got := EvaluateNetworkConsistency(network, []string{"America/Los_Angeles"}, []string{"223.5.5.5"})

	if got.Status != model.StatusWarning {
		t.Fatalf("Status = %q, want warning; evidence=%#v", got.Status, got.Evidence)
	}
	if !strings.Contains(got.Summary, "DNS") {
		t.Fatalf("Summary = %q", got.Summary)
	}
}

func TestEvaluateNetworkConsistencyWarnsOnChinaTimezoneWithNonChinaExit(t *testing.T) {
	network := model.CheckResult{
		ID:       "network",
		Title:    "Network",
		Status:   model.StatusOK,
		Summary:  "US · AS15169 Google LLC",
		Evidence: []string{"203.0.113.10", "US", "California", "Los Angeles", "AS15169 Google LLC"},
	}

	got := EvaluateNetworkConsistency(network, []string{"Asia/Shanghai"}, []string{"8.8.8.8"})

	if got.Status != model.StatusWarning {
		t.Fatalf("Status = %q, want warning; evidence=%#v", got.Status, got.Evidence)
	}
	if !strings.Contains(got.Summary, "timezone") {
		t.Fatalf("Summary = %q", got.Summary)
	}
}

func TestEvaluateNetworkConsistencyNoticesHostingLikeASN(t *testing.T) {
	network := model.CheckResult{
		ID:       "network",
		Title:    "Network",
		Status:   model.StatusOK,
		Summary:  "JP · AS3258 xTom Japan Corporation",
		Evidence: []string{"203.0.113.10", "JP", "Tokyo", "Tokyo", "AS3258 xTom Japan Corporation"},
	}

	got := EvaluateNetworkConsistency(network, []string{"Asia/Tokyo"}, []string{"1.1.1.1"})

	if got.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice; evidence=%#v", got.Status, got.Evidence)
	}
	if !strings.Contains(got.Summary, "hosting-like") {
		t.Fatalf("Summary = %q", got.Summary)
	}
}
