package checks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/risk"
)

var Version = "0.1.0"

type BuildOptions struct {
	SkipNetwork      bool
	Env              []string
	Timezones        []string
	DNSResolvers     []string
	Device           DeviceInfo
	SystemProxy      SystemProxyInfo
	ShellFiles       []string
	ClaudePath       string
	Runner           model.CommandRunner
	Endpoint         string
	NetworkCachePath string
	NetworkCacheTTL  time.Duration
	Now              func() time.Time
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
}

func BuildReportFromSystemOptions(opts SystemOptions) model.Report {
	runner := RunCommand
	ttl := opts.NetworkCacheTTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return BuildReport(BuildOptions{
		SkipNetwork:      opts.SkipNetwork,
		Env:              os.Environ(),
		Timezones:        DetectTimezones(runner),
		DNSResolvers:     DetectDNSResolvers(runner),
		Device:           DetectDeviceInfo(runner),
		SystemProxy:      DetectSystemProxy(runner),
		ShellFiles:       DefaultShellFiles(),
		ClaudePath:       DefaultClaudeSettingsPath(),
		Runner:           runner,
		Endpoint:         opts.Endpoint,
		NetworkCachePath: DefaultNetworkCachePath(),
		NetworkCacheTTL:  ttl,
	})
}

func DetectDNSResolvers(runner model.CommandRunner) []string {
	if runner == nil {
		return nil
	}
	out, err := runner("scutil", "--dns")
	if err != nil {
		return nil
	}
	return ParseDNSResolvers(out)
}

func DetectDeviceInfo(runner model.CommandRunner) DeviceInfo {
	if runner == nil {
		return DeviceInfo{}
	}
	info := DeviceInfo{}
	if out, err := runner("defaults", "read", "-g", "AppleLanguages"); err == nil {
		info.Languages = strings.TrimSpace(out)
	}
	if out, err := runner("defaults", "read", "-g", "AppleLocale"); err == nil {
		info.Locale = strings.TrimSpace(out)
	}
	if out, err := runner("defaults", "read", "com.apple.HIToolbox", "AppleEnabledInputSources"); err == nil {
		info.InputSources = strings.TrimSpace(out)
	}
	if out, err := runner("scutil", "--get", "ComputerName"); err == nil {
		info.ComputerName = strings.TrimSpace(out)
	}
	if out, err := runner("scutil", "--get", "HostName"); err == nil {
		info.HostName = strings.TrimSpace(out)
	}
	if out, err := runner("scutil", "--get", "LocalHostName"); err == nil {
		info.LocalHostName = strings.TrimSpace(out)
	}
	return info
}

func DetectTimezones(runner model.CommandRunner) []string {
	zones := []string{}
	if link, err := os.Readlink("/etc/localtime"); err == nil {
		if idx := strings.Index(link, "zoneinfo/"); idx >= 0 {
			zones = append(zones, link[idx+len("zoneinfo/"):])
		} else {
			zones = append(zones, link)
		}
	}
	if tz := os.Getenv("TZ"); strings.TrimSpace(tz) != "" {
		zones = append(zones, tz)
	}
	if runner != nil {
		if out, err := runner("node", "-e", "console.log(Intl.DateTimeFormat().resolvedOptions().timeZone)"); err == nil {
			zones = append(zones, strings.TrimSpace(out))
		}
	}
	return zones
}

func DetectSystemProxy(runner model.CommandRunner) SystemProxyInfo {
	if runner == nil {
		return SystemProxyInfo{}
	}
	out, err := runner("scutil", "--proxy")
	if err != nil {
		return SystemProxyInfo{}
	}
	return ParseSystemProxy(out)
}

func DefaultShellFiles() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".zshenv"),
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".profile"),
	}
}

func DefaultClaudeSettingsPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", "settings.json")
}

func DefaultNetworkCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cache", "envsentinel", "ipinfo.json")
}

func RunCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
