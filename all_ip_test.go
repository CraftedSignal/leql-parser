package leql

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// Rapid7 defines ALL as AND over keys and IP(...) as a CIDR predicate.
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
func TestAllIPMatchesExplicitConjunction(t *testing.T) {
	for _, operand := range []string{`IP(10.0.0.0/8)`, `IP("10.0.0.0/8")`} {
		for _, form := range []struct {
			prefix, suffix string
			want           func(bool, bool, bool) bool
		}{
			{"where(", ")", func(a, b, c bool) bool { return a && b }},
			{"where(NOT (", "))", func(a, b, c bool) bool { return !a || !b }},
			{"where(NOT NOT (", "))", func(a, b, c bool) bool { return a && b }},
			{"where((", ") OR c=yes)", func(a, b, c bool) bool { return a && b || c }},
			{"where(NOT (", ") AND c=yes, loose)", func(a, b, c bool) bool { return (!a || !b) && c }},
		} {
			query := form.prefix + "ALL(a,b) = " + operand + form.suffix
			reference := form.prefix + "a = " + operand + " AND b = " + operand + form.suffix
			for api, parse := range exclusionParseAPIs() {
				got, want := parse(query), parse(reference)
				if len(got.Errors)+len(want.Errors) != 0 || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s %s differs from explicit AND: %v / %v", api, query, got.Errors, want.Errors)
				}
				for _, cond := range got.Conditions {
					if cond.Field == "c" {
						continue
					}
					kind := OperandCIDR
					if strings.Contains(operand, `"`) {
						kind = OperandString
					}
					if cond.Operator != "cidr" || cond.CaseInsensitive || cond.RegexFlags != "" || cond.RHS == nil || cond.RHS.Kind != kind || cond.RHS.Wrapper != OperandIP || cond.RHS.Value != "10.0.0.0/8" {
						t.Fatalf("%s lost IP metadata: %+v", api, cond)
					}
				}
				// Rows represent present fields independently passing/failing the CIDR
				// predicate. Expectations are authored Boolean functions, not extraction.
				for mask := 0; mask < 8; mask++ {
					a, b, c := mask&1 != 0, mask&2 != 0, mask&4 != 0
					fields := map[string]bool{"a": a, "b": b, "c": c}
					if evalAllStringParse(t, got.Expression, got.Conditions, fields) != form.want(a, b, c) {
						t.Errorf("%s mask%d %s", api, mask, query)
					}
				}
			}
			for api, analyze := range exclusionSemanticAPIs() {
				got, want := analyze(query), analyze(reference)
				if len(got.Errors)+len(want.Errors) != 0 || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s %s semantic mismatch: %v/%v", api, query, got.Errors, want.Errors)
				}
				for mask := 0; mask < 8; mask++ {
					a, b, c := mask&1 != 0, mask&2 != 0, mask&4 != 0
					if evalAllStringSemantic(t, got.Expression, map[string]bool{"a": a, "b": b, "c": c}) != form.want(a, b, c) {
						t.Errorf("%s mask%d %s", api, mask, query)
					}
				}
			}
		}
	}
}

func TestAllIPRestrictionsAndBudgets(t *testing.T) {
	for _, q := range []string{`where(ALL(a,b) = IP())`, `where(ALL(a,b) = IP(/x/i))`, `where(ALL(a,b) > IP(10.0.0.0/8))`, `where(ALL(a,b) == IP(10.0.0.0/8))`, `where(ALL(a,b) NOT = IP(10.0.0.0/8))`} {
		for api, parse := range exclusionParseAPIs() {
			if r := parse(q); len(r.Errors) == 0 {
				t.Errorf("%s accepted unsupported %s", api, q)
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			if r := analyze(q); len(r.Errors) == 0 {
				t.Errorf("%s accepted unsupported %s", api, q)
			}
		}
	}
	q := `where(ALL(a,b) = IP(10.0.0.0/8))`
	limits := defaultParseLimits()
	limits.maxOutputItems = 2
	if r := extractConditionsContext(context.Background(), q, limits); len(r.Errors) == 0 || !strings.Contains(r.Errors[0], "output") || len(r.Conditions) != 0 || r.Expression != nil {
		t.Fatalf("non-atomic output limit: %+v", r)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r := ExtractConditionsContext(ctx, q); len(r.Errors) == 0 || len(r.Conditions) != 0 {
		t.Fatalf("cancellation: %+v", r)
	}
	r := ExtractConditions(q)
	if len(r.Conditions) != 2 {
		t.Fatalf("ownership fixture: %+v", r)
	}
	r.Conditions[0].RHS.Value = "changed"
	if r.Conditions[1].RHS.Value != "10.0.0.0/8" {
		t.Fatal("shared compound IP operands")
	}
}
