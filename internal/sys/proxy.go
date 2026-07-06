package sys

import "strings"

// SystemProxyInfo captures parsed macOS system proxy settings.
type SystemProxyInfo struct {
	Enabled bool
	HTTP    string
	HTTPS   string
	SOCKS   string
}

// ParseSystemProxy parses the output of `scutil --proxy`.
func ParseSystemProxy(raw string) SystemProxyInfo {
	values := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}

	info := SystemProxyInfo{}
	if values["HTTPEnable"] == "1" {
		info.Enabled = true
		info.HTTP = joinHostPort(values["HTTPProxy"], values["HTTPPort"])
	}
	if values["HTTPSEnable"] == "1" {
		info.Enabled = true
		info.HTTPS = joinHostPort(values["HTTPSProxy"], values["HTTPSPort"])
	}
	if values["SOCKSEnable"] == "1" {
		info.Enabled = true
		info.SOCKS = joinHostPort(values["SOCKSProxy"], values["SOCKSPort"])
	}
	return info
}

func joinHostPort(host string, port string) string {
	host = strings.TrimSpace(host)
	port = strings.TrimSpace(port)
	if host == "" {
		return ""
	}
	if port == "" {
		return host
	}
	return host + ":" + port
}
