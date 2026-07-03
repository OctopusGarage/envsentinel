package checks

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

func TestCheckNetworkExitSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":"203.0.113.10","country":"US","region":"California","city":"Los Angeles","org":"AS123 Test Provider"}`))
	}))
	defer server.Close()

	got := CheckNetworkExit(server.URL, false)

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok", got.Status)
	}
	if !strings.Contains(got.Summary, "US") {
		t.Fatalf("Summary = %q", got.Summary)
	}
}

func TestCheckNetworkExitJapanIsOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":"203.0.113.11","country":"JP","region":"Tokyo","city":"Tokyo","org":"AS123 Test Provider"}`))
	}))
	defer server.Close()

	got := CheckNetworkExit(server.URL, false)

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok", got.Status)
	}
}

func TestCheckNetworkExitChinaIsHigh(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":"203.0.113.12","country":"CN","region":"Shanghai","city":"Shanghai","org":"AS123 Test Provider"}`))
	}))
	defer server.Close()

	got := CheckNetworkExit(server.URL, false)

	if got.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", got.Status)
	}
}

func TestCheckNetworkExitSkipped(t *testing.T) {
	got := CheckNetworkExit("https://example.invalid", true)

	if got.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", got.Status)
	}
}

func TestCheckNetworkExitBadResponseIsNotice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer server.Close()

	got := CheckNetworkExit(server.URL, false)

	if got.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", got.Status)
	}
}

func TestCheckNetworkExitWithCacheUsesFreshCache(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), "ipinfo.json")
	now := time.Date(2026, 7, 3, 10, 0, 0, 0, time.UTC)
	if err := WriteNetworkCache(cachePath, ipInfoResponse{
		IP:      "203.0.113.20",
		Country: "JP",
		Region:  "Tokyo",
		City:    "Tokyo",
		Org:     "AS123 Cached Provider",
	}, now.Add(-time.Minute)); err != nil {
		t.Fatalf("write cache: %v", err)
	}

	got := CheckNetworkExitWithCache("https://example.invalid", false, NetworkCacheOptions{
		Path: cachePath,
		TTL:  5 * time.Minute,
		Now:  func() time.Time { return now },
	})

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok", got.Status)
	}
	if !strings.Contains(got.Summary, "cached") {
		t.Fatalf("Summary should mention cached result: %q", got.Summary)
	}
	if !strings.Contains(got.Summary, "JP") {
		t.Fatalf("Summary = %q, want JP", got.Summary)
	}
}

func TestCheckNetworkExitWithCacheRefreshesExpiredCache(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), "ipinfo.json")
	now := time.Date(2026, 7, 3, 10, 0, 0, 0, time.UTC)
	if err := WriteNetworkCache(cachePath, ipInfoResponse{Country: "JP", Org: "Old"}, now.Add(-10*time.Minute)); err != nil {
		t.Fatalf("write cache: %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":"203.0.113.21","country":"US","region":"California","city":"Los Angeles","org":"AS123 Fresh Provider"}`))
	}))
	defer server.Close()

	got := CheckNetworkExitWithCache(server.URL, false, NetworkCacheOptions{
		Path: cachePath,
		TTL:  5 * time.Minute,
		Now:  func() time.Time { return now },
	})

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok", got.Status)
	}
	if !strings.Contains(got.Summary, "US") {
		t.Fatalf("Summary = %q, want refreshed US", got.Summary)
	}
}
