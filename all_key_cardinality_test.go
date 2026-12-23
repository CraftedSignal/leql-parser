package leql

import "testing"

// Rapid7 documents ALL as a compound-key expression with two or more keys.
// This is a syntax-only boundary; it says nothing about runtime null or missing values.
// https://docs.rapid7.com/insightidr/components-for-building-a-query/#compound-keys
func TestAllRequiresAtLeastTwoKeys(t *testing.T) {
	for _, query := range []string{
		`where(ALL() CONTAINS "x")`,
		`where(ALL(a) CONTAINS "x")`,
		`where(ALL(a,) CONTAINS "x")`,
	} {
		for i, result := range allStringAPIResults(query) {
			if len(result.parsed.Errors) == 0 || len(result.semantic.Errors) == 0 {
				t.Errorf("API%d accepted malformed compound-key expression %s", i, query)
			}
		}
	}
	for i, result := range allStringAPIResults(`where(ALL(a,b) CONTAINS "x")`) {
		if len(result.parsed.Errors) != 0 || len(result.semantic.Errors) != 0 {
			t.Errorf("API%d rejected valid two-key expression: %v / %v", i, result.parsed.Errors, result.semantic.Errors)
		}
	}
}
