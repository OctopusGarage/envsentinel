package checks

import (
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestClassifyTimezone(t *testing.T) {
	tests := []struct {
		zone string
		want model.Status
	}{
		{zone: "Asia/Shanghai", want: model.StatusHigh},
		{zone: "Asia/Urumqi", want: model.StatusHigh},
		{zone: "Asia/Singapore", want: model.StatusOK},
		{zone: "Asia/Taipei", want: model.StatusOK},
		{zone: "America/Los_Angeles", want: model.StatusOK},
		{zone: "", want: model.StatusNotice},
	}

	for _, tt := range tests {
		t.Run(tt.zone, func(t *testing.T) {
			got := ClassifyTimezone(tt.zone)
			if got != tt.want {
				t.Fatalf("ClassifyTimezone(%q) = %q, want %q", tt.zone, got, tt.want)
			}
		})
	}
}

func TestTimezoneCheckUsesHighestRiskEvidence(t *testing.T) {
	result := EvaluateTimezone([]string{"Asia/Taipei", "Asia/Shanghai"})

	if result.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", result.Status)
	}
	if result.Summary == "" {
		t.Fatalf("expected summary")
	}
}
