package leql

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// Rapid7 defines ALL as AND over compound keys. The examples here apply only
// positive operators and explicit outer NOT; postfix ALL(...) NOT is not assumed.
// https://docs.rapid7.com/insightidr/components-for-building-a-query/#compound-keys
func TestAllStringOperatorsMatchExplicitAnd(t *testing.T) {
	cases := []struct {
		syntax, operator, value string
		insensitive             bool
	}{
		{"IN", "in", `["alpha","zz"]`, false}, {"IIN", "iin", `["ALPHA","ZZ"]`, true},
		{"CONTAINS", "contains", `"al"`, false}, {"ICONTAINS", "icontains", `"AL"`, true},
		{"STARTS-WITH", "startswith", `"al"`, false}, {"ISTARTS-WITH", "istartswith", `"AL"`, true},
		{"ENDS-WITH", "endswith", `"ha"`, false}, {"IENDS-WITH", "iendswith", `"HA"`, true},
		{"CONTAINS-ANY", "contains_any", `["al","zz"]`, false}, {"ICONTAINS-ANY", "icontains_any", `["AL","ZZ"]`, true},
		{"CONTAINS-ALL", "contains_all", `["al","ha"]`, false}, {"ICONTAINS-ALL", "icontains_all", `["AL","HA"]`, true},
		{"STARTS-WITH-ANY", "startswith_any", `["al","zz"]`, false}, {"ISTARTS-WITH-ANY", "istartswith_any", `["AL","ZZ"]`, true},
		{"ENDS-WITH-ANY", "endswith_any", `["ha","zz"]`, false}, {"IENDS-WITH-ANY", "iendswith_any", `["HA","ZZ"]`, true},
	}
	for _, tc := range cases {
		t.Run(tc.syntax, func(t *testing.T) {
			predicate := "ALL(a,b) " + tc.syntax + " " + tc.value
			explicit := "a " + tc.syntax + " " + tc.value + " AND b " + tc.syntax + " " + tc.value
			for _, form := range []struct {
				before, after string
				want          func(bool, bool, bool) bool
			}{
				{"where(", ")", func(a, b, c bool) bool { return a && b }},
				{"where(NOT (", "))", func(a, b, c bool) bool { return !a || !b }},
				{"where(NOT NOT (", "))", func(a, b, c bool) bool { return a && b }},
				{"where((", ") OR c=yes)", func(a, b, c bool) bool { return a && b || c }},
				{"where(NOT (", ") AND c=yes, loose)", func(a, b, c bool) bool { return (!a || !b) && c }},
			} {
				query, reference := form.before+predicate+form.after, form.before+explicit+form.after
				got, want := allStringAPIResults(query), allStringAPIResults(reference)
				for i, r := range got {
					if len(r.parsed.Errors)+len(r.semantic.Errors) != 0 {
						t.Fatalf("API%d %s: %v / %v", i, query, r.parsed.Errors, r.semantic.Errors)
					}
					if !reflect.DeepEqual(r.parsed, want[i].parsed) || !reflect.DeepEqual(r.semantic, want[i].semantic) {
						t.Fatalf("API%d compound differs from explicit AND: %s", i, query)
					}
					for _, c := range r.parsed.Conditions {
						if c.Field == "c" {
							continue
						}
						if c.Operator != tc.operator || c.CaseInsensitive != tc.insensitive || c.RHS == nil || c.RegexFlags != "" {
							t.Fatalf("lost operator metadata: %+v", c)
						}
						if tc.value[0] == '[' {
							if c.RHS.Kind != OperandList || len(c.RHS.Items) != 2 || c.RHS.Items[0].Kind != OperandString || c.RHS.Items[1].Kind != OperandString {
								t.Fatalf("lost typed list: %+v", c.RHS)
							}
						} else if c.RHS.Kind != OperandString {
							t.Fatalf("lost scalar type: %+v", c.RHS)
						}
					}
					// Present scalar fields independently satisfy or fail the authored
					// string predicate. ALL requires both successes; outer NOT complements
					// that conjunction, rather than requiring both predicates to fail.
					for mask := 0; mask < 8; mask++ {
						a, b, c := mask&1 != 0, mask&2 != 0, mask&4 != 0
						fields := map[string]bool{"a": a, "b": b, "c": c}
						if p, s := evalAllStringParse(t, r.parsed.Expression, r.parsed.Conditions, fields), evalAllStringSemantic(t, r.semantic.Expression, fields); p != form.want(a, b, c) || s != form.want(a, b, c) {
							t.Fatalf("API%d mask%d %s: parsed=%v semantic=%v", i, mask, query, p, s)
						}
					}
				}
			}
		})
	}
}

func TestAllStringOperatorRestrictions(t *testing.T) {
	for _, q := range []string{`where(ALL() CONTAINS "x")`, `where(ALL(a) CONTAINS "x")`, `where(ALL(a,) CONTAINS "x")`, `where(ALL(a,b) CONTAINS-ANY [])`, `where(ALL(a,b) CONTAINS-ANY [/x/])`, `where(ALL(a,b) CONTAINS NOCASE("x"))`, `where(ALL(a,b) NOT CONTAINS "x")`} {
		for i, r := range allStringAPIResults(q) {
			if len(r.parsed.Errors) == 0 || len(r.semantic.Errors) == 0 {
				t.Errorf("API%d accepted unsupported/malformed %s", i, q)
			}
		}
	}
}

type allStringAPIResult struct {
	parsed   *ParseResult
	semantic *SemanticQuery
}

func allStringAPIResults(q string) []allStringAPIResult {
	ctx := context.Background()
	options := Options{KnownFields: []string{"a", "b", "c"}}
	return []allStringAPIResult{
		{ExtractConditions(q), AnalyzeQuery(q)},
		{ExtractConditionsContext(ctx, q), AnalyzeQueryContext(ctx, q)},
		{ExtractConditionsWithOptions(q, options), AnalyzeQueryWithOptions(q, options)},
		{ExtractConditionsContextWithOptions(ctx, q, options), AnalyzeQueryContextWithOptions(ctx, q, options)},
	}
}
func evalAllStringParse(t *testing.T, e *ConditionExpression, conditions []Condition, fields map[string]bool) bool {
	t.Helper()
	if e == nil {
		t.Fatal("missing expression")
	}
	if e.Operator == BooleanCondition {
		return evalAllStringLeaf(t, &conditions[e.ConditionIndex], fields)
	}
	values := make([]bool, 0, len(e.Children))
	for _, child := range e.Children {
		values = append(values, evalAllStringParse(t, child, conditions, fields))
	}
	return evalAllStringGroup(t, e.Operator, values)
}
func evalAllStringSemantic(t *testing.T, e *SemanticExpression, fields map[string]bool) bool {
	t.Helper()
	if e == nil {
		t.Fatal("missing semantic expression")
	}
	if e.Operator == BooleanCondition {
		return evalAllStringLeaf(t, e.Condition, fields)
	}
	values := make([]bool, 0, len(e.Children))
	for _, child := range e.Children {
		values = append(values, evalAllStringSemantic(t, child, fields))
	}
	return evalAllStringGroup(t, e.Operator, values)
}
func evalAllStringLeaf(t *testing.T, c *Condition, fields map[string]bool) bool {
	t.Helper()
	v, ok := fields[c.Field]
	if !ok {
		t.Fatalf("unknown field: %+v", c)
	}
	return v != c.Negated
}
func evalAllStringGroup(t *testing.T, op BooleanOperator, values []bool) bool {
	t.Helper()
	if len(values) < 2 || (op != BooleanAnd && op != BooleanOr) {
		t.Fatalf("invalid group: %s", op)
	}
	result := op == BooleanAnd
	for _, v := range values {
		if op == BooleanAnd {
			result = result && v
		} else {
			result = result || v
		}
	}
	return result
}

func TestAllStringOperatorBudgetsAndOwnership(t *testing.T) {
	for _, query := range []string{`where(ALL(a,b) CONTAINS "al")`, `where(ALL(a,b) CONTAINS-ALL ["al","ha"])`} {
		limits := defaultParseLimits()
		limits.maxOutputItems = 2
		r := extractConditionsContext(context.Background(), query, limits)
		if len(r.Errors) == 0 || !strings.Contains(r.Errors[0], "output") || len(r.Conditions) != 0 || r.Expression != nil {
			t.Fatalf("output limit failed atomically: %+v", r)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if r := ExtractConditionsContext(ctx, query); len(r.Errors) == 0 || len(r.Conditions) != 0 {
			t.Fatalf("cancellation ignored: %+v", r)
		}
		if r := AnalyzeQueryContext(ctx, query); len(r.Errors) == 0 || len(r.Conditions) != 0 {
			t.Fatalf("semantic cancellation ignored: %+v", r)
		}
	}
	r := ExtractConditions(`where(ALL(a,b) CONTAINS-ALL ["al","ha"])`)
	if len(r.Errors) != 0 || len(r.Conditions) != 2 {
		t.Fatalf("ownership fixture: %+v", r)
	}
	r.Conditions[0].RHS.Items[0].Value = "changed"
	if r.Conditions[1].RHS.Items[0].Value != "al" {
		t.Fatal("compound keys share mutable typed list items")
	}
}
