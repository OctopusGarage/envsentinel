package checks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

type ipInfoResponse struct {
	IP      string `json:"ip"`
	Country string `json:"country"`
	Region  string `json:"region"`
	City    string `json:"city"`
	Org     string `json:"org"`
}

type NetworkCacheOptions struct {
	Path string
	TTL  time.Duration
	Now  func() time.Time
}

type networkCacheFile struct {
	FetchedAt time.Time      `json:"fetched_at"`
	Data      ipInfoResponse `json:"data"`
}

func CheckNetworkExit(endpoint string, skip bool) model.CheckResult {
	if skip {
		return model.CheckResult{
			ID:             "network",
			Title:          "Network",
			Status:         model.StatusNotice,
			Summary:        "network exit check skipped",
			Recommendation: "Run without --no-network to verify exit country and ASN.",
		}
	}
	result, _, _ := fetchNetworkExit(endpoint)
	return result
}

func CheckNetworkExitWithCache(endpoint string, skip bool, opts NetworkCacheOptions) model.CheckResult {
	if skip {
		return CheckNetworkExit(endpoint, true)
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.TTL <= 0 {
		opts.TTL = 5 * time.Minute
	}
	if opts.Path != "" {
		if cached, fetchedAt, ok := ReadNetworkCache(opts.Path); ok && opts.Now().Sub(fetchedAt) <= opts.TTL {
			result := evaluateNetworkInfo(cached)
			result.Summary += " · cached"
			return result
		}
	}

	result, data, ok := fetchNetworkExit(endpoint)
	if ok && opts.Path != "" {
		_ = WriteNetworkCache(opts.Path, data, opts.Now())
	}
	return result
}

func ReadNetworkCache(path string) (ipInfoResponse, time.Time, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ipInfoResponse{}, time.Time{}, false
	}
	var cached networkCacheFile
	if err := json.Unmarshal(data, &cached); err != nil {
		return ipInfoResponse{}, time.Time{}, false
	}
	if cached.FetchedAt.IsZero() {
		return ipInfoResponse{}, time.Time{}, false
	}
	return cached.Data, cached.FetchedAt, true
}

func WriteNetworkCache(path string, data ipInfoResponse, fetchedAt time.Time) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	bytes, err := json.Marshal(networkCacheFile{FetchedAt: fetchedAt.UTC(), Data: data})
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes, 0600)
}

func fetchNetworkExit(endpoint string) (model.CheckResult, ipInfoResponse, bool) {
	client := http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get(endpoint)
	if err != nil {
		return networkNotice("network exit check failed"), ipInfoResponse{}, false
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return networkNotice(fmt.Sprintf("network endpoint returned HTTP %d", resp.StatusCode)), ipInfoResponse{}, false
	}

	var decoded ipInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return networkNotice("network endpoint returned invalid JSON"), ipInfoResponse{}, false
	}

	return evaluateNetworkInfo(decoded), decoded, true
}

func evaluateNetworkInfo(decoded ipInfoResponse) model.CheckResult {
	status := model.StatusOK
	if decoded.Country == "" {
		status = model.StatusNotice
	} else if decoded.Country == "CN" {
		status = model.StatusHigh
	}

	evidence := []string{}
	for _, value := range []string{decoded.IP, decoded.Country, decoded.Region, decoded.City, decoded.Org} {
		if strings.TrimSpace(value) != "" {
			evidence = append(evidence, value)
		}
	}

	return model.CheckResult{
		ID:             "network",
		Title:          "Network",
		Status:         status,
		Summary:        networkSummary(decoded),
		Evidence:       evidence,
		Recommendation: networkRecommendation(status),
	}
}

func networkNotice(summary string) model.CheckResult {
	return model.CheckResult{
		ID:             "network",
		Title:          "Network",
		Status:         model.StatusNotice,
		Summary:        summary,
		Recommendation: "Check network connectivity or rerun with --no-network.",
	}
}

func networkSummary(info ipInfoResponse) string {
	parts := []string{}
	if info.Country != "" {
		parts = append(parts, info.Country)
	}
	if info.Org != "" {
		parts = append(parts, info.Org)
	}
	if len(parts) == 0 {
		return "network exit detected without country details"
	}
	return strings.Join(parts, " · ")
}

func networkRecommendation(status model.Status) string {
	if status == model.StatusHigh {
		return "Review your network exit because it appears to be in mainland China."
	}
	return ""
}
