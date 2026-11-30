package leql_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	leql "github.com/craftedsignal/leql-parser"
)

func jsonRoundTrip[T any](t *testing.T, in *T) *T {
	t.Helper()
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return &out
}

// Rapid7 documents AND, OR, NOT and parentheses for grouping:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
// The variants add only whitespace and parentheses that preserve precedence.
// Both trees are compared in full: meaningful groups are never erased.
func TestBooleanFormattingMetamorphisms(t *testing.T) {
	cases := []struct {
		name, base string
		variants   []string
		count      int
		root       leql.BooleanOperator
	}{
		{"single", `where(status=200)`, []string{`where( ( status = 200 ) )`, `where(((status=200)))`}, 1, leql.BooleanCondition},
		{"and", `where(user="alice" AND status=200)`, []string{`where((user="alice") AND (status=200))`, `where( ( user = "alice" AND status = 200 ) )`}, 2, leql.BooleanAnd},
		{"precedence", `where(a=yes OR b=yes AND c=yes)`, []string{`where((a=yes) OR ((b=yes) AND (c=yes)))`, `where( a = yes OR ( b = yes AND c = yes ) )`}, 3, leql.BooleanOr},
		{"grouping", `where((a=yes OR b=yes) AND c=yes)`, []string{`where(((a=yes) OR (b=yes)) AND (c=yes))`, `where( ( ( a = yes OR b = yes ) AND c = yes ) )`}, 3, leql.BooleanAnd},
		{"negation", `where(NOT user="alice" AND status=200)`, []string{`where((NOT user="alice") AND (status=200))`, `where( (NOT (user = "alice")) AND status = 200 )`}, 2, leql.BooleanAnd},
		{"variable", `where(geoip_organization=${single_low_cost_vpn} OR status=200)`, []string{`where((geoip_organization=${single_low_cost_vpn}) OR (status=200))`, `where( ( geoip_organization = ${single_low_cost_vpn} OR status = 200 ) )`}, 2, leql.BooleanOr},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantParse, wantSemantic := leql.ExtractConditions(tc.base), leql.AnalyzeQuery(tc.base)
			if len(wantParse.Errors) != 0 || len(wantSemantic.Errors) != 0 {
				t.Fatalf("invalid baseline: parse %v; semantic %v", wantParse.Errors, wantSemantic.Errors)
			}
			if len(wantParse.Conditions) != tc.count || len(wantSemantic.Conditions) != tc.count || wantParse.Expression == nil || wantSemantic.Expression == nil || wantParse.Expression.Operator != tc.root || wantSemantic.Expression.Operator != tc.root {
				t.Fatalf("incomplete baseline: parse %+v; semantic %+v", wantParse, wantSemantic)
			}
			if tc.name == "variable" {
				operand := wantParse.Conditions[0].RHS
				if operand == nil || operand.Kind != leql.OperandVariable || operand.Value != `${single_low_cost_vpn}` {
					t.Fatalf("variable lost: %+v", operand)
				}
			}
			if tc.name == "and" {
				first, second := wantParse.Conditions[0].RHS, wantParse.Conditions[1].RHS
				if first == nil || first.Kind != leql.OperandString || first.Value != "alice" || second == nil || second.Kind != leql.OperandNumber || second.Value != "200" {
					t.Fatalf("typed operands lost: %+v %+v", first, second)
				}
			}
			if tc.name == "negation" && !wantParse.Conditions[0].Negated {
				t.Fatalf("negation lost: %+v", wantParse.Conditions[0])
			}
			for _, query := range append([]string{tc.base}, tc.variants...) {
				t.Run(query, func(t *testing.T) {
					for _, got := range []*leql.ParseResult{leql.ExtractConditions(query), leql.ExtractConditionsContext(context.Background(), query)} {
						decoded := jsonRoundTrip(t, got)
						if !reflect.DeepEqual(got.Conditions, decoded.Conditions) || !reflect.DeepEqual(got.Expression, decoded.Expression) {
							t.Error("JSON changed extracted conditions or expression")
						}
						for i, actual := range []*leql.ParseResult{got, decoded} {
							expected := wantParse
							if i == 1 {
								expected = jsonRoundTrip(t, wantParse)
							}
							if !reflect.DeepEqual(actual, expected) {
								t.Errorf("extraction differs:\n got %+v\nwant %+v", actual, wantParse)
							}
						}
					}
					for _, got := range []*leql.SemanticQuery{leql.AnalyzeQuery(query), leql.AnalyzeQueryContext(context.Background(), query)} {
						decoded := jsonRoundTrip(t, got)
						if !reflect.DeepEqual(got.Conditions, decoded.Conditions) || !reflect.DeepEqual(got.Expression, decoded.Expression) {
							t.Error("JSON changed semantic conditions or expression")
						}
						for i, actual := range []*leql.SemanticQuery{got, decoded} {
							expected := wantSemantic
							if i == 1 {
								expected = jsonRoundTrip(t, wantSemantic)
							}
							if !reflect.DeepEqual(actual, expected) {
								t.Errorf("semantic query differs:\n got %+v\nwant %+v", actual, wantSemantic)
							}
						}
					}
				})
			}
		})
	}
}

func TestBooleanFormattingNegativeControls(t *testing.T) {
	for _, pair := range [][2]string{
		{`where(a=yes OR b=yes AND c=yes)`, `where((a=yes OR b=yes) AND c=yes)`},
		{`where(a=yes)`, `where(NOT a=yes)`},
		{`where(a=200)`, `where(a="200")`},
	} {
		a, b := leql.ExtractConditions(pair[0]), leql.ExtractConditions(pair[1])
		sa, sb := leql.AnalyzeQuery(pair[0]), leql.AnalyzeQuery(pair[1])
		if len(a.Errors) != 0 || len(b.Errors) != 0 || len(sa.Errors) != 0 || len(sb.Errors) != 0 {
			t.Fatalf("invalid controls %q, %q", pair[0], pair[1])
		}
		if reflect.DeepEqual(a.Expression, b.Expression) && reflect.DeepEqual(a.Conditions, b.Conditions) {
			t.Errorf("extraction failed to distinguish %q and %q", pair[0], pair[1])
		}
		if reflect.DeepEqual(sa.Expression, sb.Expression) {
			t.Errorf("semantic expression failed to distinguish %q and %q", pair[0], pair[1])
		}
	}
}
