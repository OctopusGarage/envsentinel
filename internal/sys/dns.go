package sys

import (
	"net"
	"strings"
)

// ParseDNSResolvers extracts IPv4 nameservers from `scutil --dns` output.
func ParseDNSResolvers(raw string) []string {
	seen := map[string]bool{}
	resolvers := []string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "nameserver[") {
			continue
		}
		_, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if net.ParseIP(value) == nil || seen[value] {
			continue
		}
		seen[value] = true
		resolvers = append(resolvers, value)
	}
	return resolvers
}
