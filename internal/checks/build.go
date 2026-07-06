package checks

import (
	"os"
	"time"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/risk"
	"github.com/OctopusGarage/envsentinel/internal/sys"
)

// Version is set at build time via ldflags.
var Version = "0.1.0"

type BuildOptions struct {
	SkipNetwork      bool
	Env              []string
	Timezones        []string
	DNSResolvers     []string
	Device           sys.DeviceInfo
	SystemProxy      sys.SystemProxyInfo
	ShellFiles       []string
	ClaudePath       string
	Runner           model.CommandRunner
	Endpoint         string
	NetworkCachePath string
	NetworkCacheTTL  time.Duration
	Now              func() time.Time
	BrowserDir       string
}

func BuildReport(opts BuildOptions) model.Report {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Endpoint == "" {
		opts.Endpoint = "https://ipinfo.io/json"
	}

	checks := []model.CheckResult{
		timedCheck(func() model.CheckResult { return EvaluateTimezone(opts.Timezones) }),
		timedCheck(func() model.CheckResult { return EvaluateSystemProxy(opts.SystemProxy) }),
		timedCheck(func() model.CheckResult { return EvaluateDeviceLocality(opts.Device) }),
		timedCheck(func() model.CheckResult { return EvaluateEnvVars(opts.Env) }),
		timedCheck(func() model.CheckResult { return ScanShellFiles(opts.ShellFiles) }),
	}

	if opts.Runner != nil {
		checks = append(checks,
			timedCheck(func() model.CheckResult {
				return EvaluateCommandValues("npm", CollectCommandValues("npm", opts.Runner, []CommandSpec{
					{Name: "proxy", Args: []string{"config", "get", "proxy"}},
					{Name: "https-proxy", Args: []string{"config", "get", "https-proxy"}},
				}))
			}),
			timedCheck(func() model.CheckResult {
				return EvaluateCommandValues("git", CollectCommandValues("git", opts.Runner, []CommandSpec{
					{Name: "http.proxy", Args: []string{"config", "--global", "--get", "http.proxy"}},
					{Name: "https.proxy", Args: []string{"config", "--global", "--get", "https.proxy"}},
				}))
			}),
			timedCheck(func() model.CheckResult {
				return EvaluateBrewConfig(CollectCommandValues("brew", opts.Runner, []CommandSpec{
					{Name: "config", Args: []string{"config"}},
				}))
			}),
		)
	}

	if opts.ClaudePath != "" {
		checks = append(checks, timedCheck(func() model.CheckResult { return ReadClaudeSettings(opts.ClaudePath) }))
	}
	var networkResult model.CheckResult
	if opts.NetworkCachePath != "" {
		networkResult = timedCheck(func() model.CheckResult {
			return CheckNetworkExitWithCache(opts.Endpoint, opts.SkipNetwork, NetworkCacheOptions{
				Path: opts.NetworkCachePath,
				TTL:  opts.NetworkCacheTTL,
				Now:  opts.Now,
			})
		})
	} else {
		networkResult = timedCheck(func() model.CheckResult { return CheckNetworkExit(opts.Endpoint, opts.SkipNetwork) })
	}
	checks = append(checks, networkResult)
	checks = append(checks, timedCheck(func() model.CheckResult {
		return EvaluateNetworkConsistency(networkResult, opts.Timezones, opts.DNSResolvers)
	}))

	if opts.BrowserDir != "" {
		checks = append(checks, timedCheck(func() model.CheckResult {
			return EvaluateBrowser(opts.BrowserDir)
		}))
	}

	return model.Report{
		Version:     Version,
		GeneratedAt: opts.Now().UTC(),
		Overall:     risk.Aggregate(checks),
		Checks:      checks,
	}
}

func timedCheck(fn func() model.CheckResult) model.CheckResult {
	start := time.Now()
	result := fn()
	elapsed := time.Since(start)
	result.DurationMS = elapsed.Milliseconds()
	if elapsed > 0 && result.DurationMS == 0 {
		result.DurationMS = 1
	}
	return result
}

func BuildReportFromSystem(skipNetwork bool) model.Report {
	return BuildReportFromSystemOptions(SystemOptions{SkipNetwork: skipNetwork})
}

type SystemOptions struct {
	SkipNetwork     bool
	Endpoint        string
	NetworkCacheTTL time.Duration
	BrowserDir      string
}

func BuildReportFromSystemOptions(opts SystemOptions) model.Report {
	runner := sys.RunCommand
	ttl := opts.NetworkCacheTTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return BuildReport(BuildOptions{
		SkipNetwork:      opts.SkipNetwork,
		Env:              os.Environ(),
		Timezones:        sys.DetectTimezones(runner),
		DNSResolvers:     sys.DetectDNSResolvers(runner),
		Device:           sys.DetectDeviceInfo(runner),
		SystemProxy:      sys.DetectSystemProxy(runner),
		ShellFiles:       sys.DefaultShellFiles(),
		ClaudePath:       sys.DefaultClaudeSettingsPath(),
		Runner:           runner,
		Endpoint:         opts.Endpoint,
		NetworkCachePath: sys.DefaultNetworkCachePath(),
		NetworkCacheTTL:  ttl,
		BrowserDir:       opts.BrowserDir,
	})
}
