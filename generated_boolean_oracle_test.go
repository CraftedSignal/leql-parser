package leql

import (
	"fmt"
	"testing"
)

// The bounded generator combines independently defined truth functions with
// Rapid7's compound-key OR, ALL-key AND and explicit Boolean grouping. Unlike
// a corpus count, every generated query is checked against all eight events.
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
func TestGeneratedCompoundBooleanTruth(t *testing.T) {
	atoms := []struct {
		text string
		eval func(bool, bool, bool) bool
	}{
		{`a=yes`, func(a, b, c bool) bool { return a }},
		{`b=yes`, func(a, b, c bool) bool { return b }},
		{`c=yes`, func(a, b, c bool) bool { return c }},
		{`a,b=yes`, func(a, b, c bool) bool { return a || b }},
		{`ALL(a,b)=yes`, func(a, b, c bool) bool { return a && b }},
		{`NOT (a,b=yes)`, func(a, b, c bool) bool { return !a && !b }},
		{`NOT (ALL(a,b)=yes)`, func(a, b, c bool) bool { return !a || !b }},
	}
	for _, left := range atoms {
		for _, right := range atoms {
			for _, op := range []string{"AND", "OR"} {
				for _, negate := range []bool{false, true} {
					text := fmt.Sprintf("(%s) %s (%s)", left.text, op, right.text)
					if negate {
						text = "NOT (" + text + ")"
					}
					query := "where(" + text + ")"
					parsed, semantic := ExtractConditions(query), AnalyzeQuery(query)
					if len(parsed.Errors) != 0 || len(semantic.Errors) != 0 {
						t.Fatalf("%s: %v / %v", query, parsed.Errors, semantic.Errors)
					}
					scopedQuery := "from(" + text + ") where(gate=yes)"
					scoped, scopedSemantic := ExtractConditions(scopedQuery), AnalyzeQuery(scopedQuery)
					if len(scoped.Errors) != 0 || len(scopedSemantic.Errors) != 0 || scoped.From == nil || scopedSemantic.From == nil {
						t.Fatalf("%s: missing source selection: %v / %v", scopedQuery, scoped.Errors, scopedSemantic.Errors)
					}
					for mask := 0; mask < 8; mask++ {
						a, b, c := mask&1 != 0, mask&2 != 0, mask&4 != 0
						lhs, rhs := left.eval(a, b, c), right.eval(a, b, c)
						want := lhs && rhs
						if op == "OR" {
							want = lhs || rhs
						}
						if negate {
							want = !want
						}
						event := map[string]bool{"a": a, "b": b, "c": c}
						if p, s := evalParsedTruth(t, parsed.Expression, parsed.Conditions, event), evalSemanticTruth(t, semantic.Expression, event); p != want || s != want {
							t.Fatalf("%s event %03b: parsed=%v semantic=%v want=%v", query, mask, p, s, want)
						}
						if p, s := evalParsedTruth(t, scoped.From.Expression, scoped.From.Conditions, event), evalSemanticTruth(t, scopedSemantic.From.Expression, event); p != want || s != want {
							t.Fatalf("%s source event %03b: parsed=%v semantic=%v want=%v", scopedQuery, mask, p, s, want)
						}
						for _, gate := range []bool{false, true} {
							event["gate"] = gate
							if p, s := evalParsedTruth(t, scoped.Expression, scoped.Conditions, event), evalSemanticTruth(t, scopedSemantic.Expression, event); p != (want && gate) || s != (want && gate) {
								t.Fatalf("%s combined event %03b gate=%v: parsed=%v semantic=%v want=%v", scopedQuery, mask, gate, p, s, want && gate)
							}
						}
					}
				}
			}
		}
	}
}
