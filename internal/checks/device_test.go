package checks

import (
	"strings"
	"testing"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/sys"
)

func TestEvaluateDeviceLocalityFindsChineseLocaleInputAndName(t *testing.T) {
	info := sys.DeviceInfo{
		Languages:    "zh-Hans, en-US",
		Locale:       "zh_CN",
		InputSources: "com.apple.inputmethod.SCIM.ITABC",
		ComputerName: "张三的 MacBook Pro",
	}

	got := EvaluateDeviceLocality(info)

	if got.Status != model.StatusNotice {
		t.Fatalf("Status = %q, want notice", got.Status)
	}
	for _, want := range []string{"languages=", "locale=", "input_sources=", "computer_name="} {
		found := false
		for _, item := range got.Evidence {
			if strings.Contains(item, want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("Evidence missing %q: %#v", want, got.Evidence)
		}
	}
}

func TestEvaluateDeviceLocalityClean(t *testing.T) {
	info := sys.DeviceInfo{
		Languages:    "en-US",
		Locale:       "en_US",
		InputSources: "com.apple.keylayout.US",
		ComputerName: "workstation",
	}

	got := EvaluateDeviceLocality(info)

	if got.Status != model.StatusOK {
		t.Fatalf("Status = %q, want ok; evidence=%#v", got.Status, got.Evidence)
	}
}
