package checks

import "testing"

func TestSetExtraChinaSignalTerms(t *testing.T) {
	old := extraChinaSignalTerms
	defer func() { extraChinaSignalTerms = old }()

	SetExtraChinaSignalTerms([]string{"example-provider"})

	if !hasChinaSignal("https://api.example-provider.test") {
		t.Fatalf("expected extra term to be treated as China signal")
	}
}
