package risk

import (
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestAggregateEmptyChecksIsOK(t *testing.T) {
	got := Aggregate(nil)

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want %q", got.Status, model.StatusOK)
	}
	if got.Score != 0 {
		t.Fatalf("Score = %d, want 0", got.Score)
	}
}

func TestAggregateUsesHighestSeverity(t *testing.T) {
	checks := []model.CheckResult{
		{Status: model.StatusOK},
		{Status: model.StatusWarning},
		{Status: model.StatusNotice},
	}

	got := Aggregate(checks)

	if got.Status != model.StatusWarning {
		t.Fatalf("Status = %q, want %q", got.Status, model.StatusWarning)
	}
	if got.Score < 50 || got.Score > 74 {
		t.Fatalf("Score = %d, want warning range", got.Score)
	}
}

func TestAggregateHighSignalDominates(t *testing.T) {
	checks := []model.CheckResult{
		{Status: model.StatusOK},
		{Status: model.StatusHigh},
		{Status: model.StatusWarning},
	}

	got := Aggregate(checks)

	if got.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want %q", got.Status, model.StatusHigh)
	}
	if got.Score < 75 || got.Score > 100 {
		t.Fatalf("Score = %d, want high range", got.Score)
	}
}

func TestAggregateSummaryNamesHighRisk(t *testing.T) {
	got := Aggregate([]model.CheckResult{{Status: model.StatusHigh}})

	if got.Summary != "High-risk Claude environment signals found" {
		t.Fatalf("Summary = %q", got.Summary)
	}
}
