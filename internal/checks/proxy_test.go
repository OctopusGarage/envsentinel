package checks

import (
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/sys"
)

func TestEvaluateSystemProxy(t *testing.T) {
	result := EvaluateSystemProxy(sys.SystemProxyInfo{Enabled: true, HTTP: "127.0.0.1:7890"})

	if result.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", result.Status)
	}
	if len(result.Evidence) == 0 {
		t.Fatalf("expected evidence")
	}
}

func TestEvaluateSystemProxyFlagsChinaHost(t *testing.T) {
	result := EvaluateSystemProxy(sys.SystemProxyInfo{Enabled: true, HTTP: "proxy.aliyun.example:7890"})

	if result.Status != model.StatusHigh {
		t.Fatalf("Status = %q, want high", result.Status)
	}
}
