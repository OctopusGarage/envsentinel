package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if got.NetworkEndpoint != "" {
		t.Fatalf("NetworkEndpoint = %q, want empty default", got.NetworkEndpoint)
	}
	if got.NetworkCacheTTL() != 5*time.Minute {
		t.Fatalf("NetworkCacheTTL = %v, want 5m", got.NetworkCacheTTL())
	}
}

func TestLoadConfigJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{
		"network_endpoint": "https://example.invalid/ip",
		"default_no_network": true,
		"network_cache_ttl_minutes": 12,
		"extra_china_terms": ["example-provider"]
	}`), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if got.NetworkEndpoint != "https://example.invalid/ip" {
		t.Fatalf("NetworkEndpoint = %q", got.NetworkEndpoint)
	}
	if !got.DefaultNoNetwork {
		t.Fatalf("DefaultNoNetwork = false, want true")
	}
	if got.NetworkCacheTTL() != 12*time.Minute {
		t.Fatalf("NetworkCacheTTL = %v, want 12m", got.NetworkCacheTTL())
	}
	if len(got.ExtraChinaTerms) != 1 || got.ExtraChinaTerms[0] != "example-provider" {
		t.Fatalf("ExtraChinaTerms = %#v", got.ExtraChinaTerms)
	}
}

func TestExampleJSON(t *testing.T) {
	got := ExampleJSON()

	if !strings.Contains(got, "network_cache_ttl_minutes") {
		t.Fatalf("example json missing ttl: %s", got)
	}
	if !strings.Contains(got, "extra_china_terms") {
		t.Fatalf("example json missing extra terms: %s", got)
	}
}

func TestInitWritesExampleConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if err := Init(path, false); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if loaded.NetworkCacheTTLMinutes != 5 {
		t.Fatalf("NetworkCacheTTLMinutes = %d, want 5", loaded.NetworkCacheTTLMinutes)
	}
}

func TestInitRefusesExistingWithoutForce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if err := Init(path, false); err == nil {
		t.Fatalf("Init returned nil error for existing file")
	}
}
