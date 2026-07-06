package sys

import (
	"os"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

// DetectDNSResolvers extracts DNS resolvers using the provided runner.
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

// DetectDeviceInfo collects macOS device locality information.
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

// DetectTimezones collects timezone signals from /etc/localtime, TZ, and Node.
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

// DetectSystemProxy collects macOS system proxy settings.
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
