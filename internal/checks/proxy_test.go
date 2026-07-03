package checks

import (
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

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

func TestEvaluateSystemProxy(t *testing.T) {
	result := EvaluateSystemProxy(SystemProxyInfo{Enabled: true, HTTP: "127.0.0.1:7890"})

	if result.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", result.Status)
	}
	if len(result.Evidence) == 0 {
		t.Fatalf("expected evidence")
	}
}

func TestEvaluateSystemProxyFlagsChinaHost(t *testing.T) {
	result := EvaluateSystemProxy(SystemProxyInfo{Enabled: true, HTTP: "proxy.aliyun.example:7890"})

	if result.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", result.Status)
	}
}
