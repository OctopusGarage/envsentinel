package sys

import "testing"

func TestParseSystemProxyDisabled(t *testing.T) {
	raw := `HTTPEnable : 0
HTTPSEnable : 0
SOCKSEnable : 0`

	got := ParseSystemProxy(raw)

	if got.Enabled {
		t.Fatalf("Enabled = true, want false")
	}
}

func TestParseSystemProxyEnabledWithHostAndPort(t *testing.T) {
	raw := `HTTPEnable : 1
HTTPProxy : 127.0.0.1
HTTPPort : 7890
HTTPSEnable : 1
HTTPSProxy : localhost
HTTPSPort : 7890
SOCKSEnable : 0`

	got := ParseSystemProxy(raw)

	if !got.Enabled {
		t.Fatalf("Enabled = false, want true")
	}
	if got.HTTP != "127.0.0.1:7890" {
		t.Fatalf("HTTP = %q", got.HTTP)
	}
	if got.HTTPS != "localhost:7890" {
		t.Fatalf("HTTPS = %q", got.HTTPS)
	}
}
