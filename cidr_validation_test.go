package leql

import (
	"context"
	"strings"
	"testing"
)

// Rapid7 documents IPv4 CIDR masks from /1 through /32.
// https://docs.rapid7.com/insightidr/components-for-building-a-query/#cidr-notation-in-siem-insightidr
func TestIPCIDRLiteralBounds(t *testing.T) {
	invalid := []string{"256.1.2.3/24", "1.2.3.4/33", "1.2.3.4/0", "99999999999999999999.2.3.4/24"}
	for _, cidr := range invalid {
		for _, input := range []string{cidr, `"` + cidr + `"`} {
			for _, query := range []string{
				`where(ip=IP(` + input + `) AND action=allow)`,
				`where(ALL(src,dst)=IP(` + input + `))`,
				`where(ip IN [IP(` + input + `),IP(10.0.0.0/8)])`,
			} {
				t.Run(query, func(t *testing.T) {
					extracted := ExtractConditionsContextWithOptions(context.Background(), query, Options{})
					semantic := AnalyzeQueryContextWithOptions(context.Background(), query, Options{})
					if !strings.Contains(strings.Join(extracted.Errors, " "), "invalid IP CIDR") || !strings.Contains(strings.Join(semantic.Errors, " "), "invalid IP CIDR") {
						t.Fatalf("missing CIDR diagnostic: extraction=%v semantic=%v", extracted.Errors, semantic.Errors)
					}
					if len(extracted.Conditions) == 0 || len(semantic.Conditions) == 0 {
						t.Fatalf("best-effort conditions missing")
					}
				})
			}
		}
	}
	for _, input := range []string{`10.0.0.1/1`, `255.255.255.255/32`, `"10.0.0.1/24"`, `${network}`, `"${network}"`, `10.0.0.1`} {
		result := ExtractConditions(`where(ip=IP(` + input + `))`)
		if len(result.Errors) != 0 {
			t.Errorf("%s: unexpected diagnostics %v", input, result.Errors)
		}
	}
}
