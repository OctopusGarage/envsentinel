package cli

import (
	"fmt"
	"io"

	"github.com/OctopusGarage/envsentinel/internal/checks"
)

func runRules(stdout io.Writer) int {
	fmt.Fprintln(stdout, "China Signal Rules")
	fmt.Fprintln(stdout, "──────────────────")
	fmt.Fprintln(stdout, "Timezone")
	fmt.Fprintln(stdout, "  - Asia/Shanghai")
	fmt.Fprintln(stdout, "  - Asia/Urumqi")
	fmt.Fprintln(stdout, "Network")
	fmt.Fprintln(stdout, "  - country=CN")
	fmt.Fprintln(stdout, "  - DNS resolver country and timezone are checked against exit context")
	fmt.Fprintln(stdout, "  - hosting-like ASN names are informational exposure signals")
	fmt.Fprintln(stdout, "Device")
	fmt.Fprintln(stdout, "  - Chinese language, locale, input source, or device-name signals are informational")
	fmt.Fprintln(stdout, "Browser")
	fmt.Fprintln(stdout, "  - language, timezone, Intl locale, Chinese fonts, and CJK rendering are weighted")
	fmt.Fprintln(stdout, "Terms")
	for _, term := range checks.ChinaSignalTerms() {
		fmt.Fprintf(stdout, "  - %s\n", term)
	}
	return 0
}
