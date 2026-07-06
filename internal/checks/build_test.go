package checks

import (
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/sys"
)

func TestBuildReportAggregatesChecksInStableOrder(t *testing.T) {
	report := BuildReport(BuildOptions{
		SkipNetwork: true,
		Env:         []string{"ANTHROPIC_BASE_URL=https://api.minimaxi.com/anthropic"},
		Timezones:   []string{"Asia/Taipei"},
		SystemProxy: sys.SystemProxyInfo{},
		ShellFiles:  nil,
		ClaudePath:  "",
	})

	if report.Overall.Status != model.StatusHigh {
		t.Fatalf("Overall status = %q, want high", report.Overall.Status)
	}
	if len(report.Checks) == 0 || report.Checks[0].ID != "timezone" {
		t.Fatalf("first check = %#v, want timezone", report.Checks)
	}
	if report.Checks[len(report.Checks)-1].ID != "network_consistency" {
		t.Fatalf("last check = %#v, want network_consistency", report.Checks[len(report.Checks)-1])
	}
	if report.Checks[2].ID != "device" {
		t.Fatalf("third check = %#v, want device", report.Checks[2])
	}
}
