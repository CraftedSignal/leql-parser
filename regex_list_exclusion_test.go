package leql

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// Rapid7 documents both != list exclusion and IN over regex / mixed values.
// != [...] already lowers to NOT IN; regex validation must agree with lowering.
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
func TestRegexListExclusionMatchesNotIn(t *testing.T) {
	for _, list := range []string{`[/bad.*/]`, `[/bad.*/i,/ok/m]`, `["literal",42,/bad.*/i,IP(10.0.0.0/8),${blocked}]`} {
		for _, pair := range [][2]string{
			{`where(a != LIST)`, `where(a NOT IN LIST)`},
			{`where(a,b != LIST)`, `where(a,b NOT IN LIST)`},
			{`where(NOT (a,b != LIST))`, `where(NOT (a,b NOT IN LIST))`},
			{`where((a,b != LIST AND c=ok) OR d=yes)`, `where((a,b NOT IN LIST AND c=ok) OR d=yes)`},
			{`where(NOT (a,b != LIST OR c=ok) AND d=yes, loose)`, `where(NOT (a,b NOT IN LIST OR c=ok) AND d=yes, loose)`},
		} {
			query, reference := strings.ReplaceAll(pair[0], "LIST", list), strings.ReplaceAll(pair[1], "LIST", list)
			for api, parse := range exclusionParseAPIs() {
				got, want := parse(query), parse(reference)
				if len(got.Errors) != 0 || len(want.Errors) != 0 || !reflect.DeepEqual(got, want) {
					t.Errorf("%s %s: errors=%v reference=%v; exclusion differs from NOT IN", api, query, got.Errors, want.Errors)
				}
			}
			for api, analyze := range exclusionSemanticAPIs() {
				got, want := analyze(query), analyze(reference)
				if len(got.Errors) != 0 || len(want.Errors) != 0 || !reflect.DeepEqual(got, want) {
					t.Errorf("%s %s: errors=%v reference=%v; semantic exclusion differs from NOT IN", api, query, got.Errors, want.Errors)
				}
			}
		}
	}
}

func TestRegexListExclusionPreservesTypedItems(t *testing.T) {
	query := `where(a,b != ["literal",42,/bad.*/i,IP(10.0.0.0/8),${blocked}])`
	want := &Operand{Kind: OperandList, Items: []Operand{
		{Kind: OperandString, Value: "literal"}, {Kind: OperandNumber, Value: "42"},
		{Kind: OperandRegex, Value: "bad.*", RegexFlags: "i"},
		{Kind: OperandCIDR, Value: "10.0.0.0/8", Wrapper: OperandIP},
		{Kind: OperandVariable, Value: "${blocked}"},
	}}
	for api, parse := range exclusionParseAPIs() {
		r := parse(query)
		if len(r.Errors) != 0 || len(r.Conditions) != 2 || literalParseShape(r.Expression) != "or(0,1)" {
			t.Fatalf("%s: %+v", api, r)
		}
		for i, c := range r.Conditions {
			if c.Field != []string{"a", "b"}[i] || c.Operator != "in" || !c.Negated || c.CaseInsensitive || c.RegexFlags != "" || !reflect.DeepEqual(c.RHS, want) {
				t.Errorf("%s lost mixed-list roles: %+v RHS=%+v", api, c, c.RHS)
			}
		}
	}
}

func TestRegexListExclusionKeepsOtherRestrictions(t *testing.T) {
	for _, query := range []string{`where(a CONTAINS-ANY [/bad.*/])`, `where(a=NOCASE(/bad.*/))`, `where(a != [IP(/bad.*/)])`, `where(a != [])`, `where(a != [/bad.*/,])`} {
		for api, parse := range exclusionParseAPIs() {
			if r := parse(query); len(r.Errors) == 0 {
				t.Errorf("%s accepted unsupported/malformed query %s", api, query)
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			if r := analyze(query); len(r.Errors) == 0 {
				t.Errorf("%s accepted unsupported/malformed query %s", api, query)
			}
		}
	}
}

func exclusionParseAPIs() map[string]func(string) *ParseResult {
	options := Options{KnownFields: []string{"a", "b", "c", "d"}}
	return map[string]func(string) *ParseResult{
		"extract":         ExtractConditions,
		"extract context": func(q string) *ParseResult { return ExtractConditionsContext(context.Background(), q) },
		"extract options": func(q string) *ParseResult { return ExtractConditionsWithOptions(q, options) },
		"extract context options": func(q string) *ParseResult {
			return ExtractConditionsContextWithOptions(context.Background(), q, options)
		},
	}
}
func exclusionSemanticAPIs() map[string]func(string) *SemanticQuery {
	options := Options{KnownFields: []string{"a", "b", "c", "d"}}
	return map[string]func(string) *SemanticQuery{
		"analyze":                 AnalyzeQuery,
		"analyze context":         func(q string) *SemanticQuery { return AnalyzeQueryContext(context.Background(), q) },
		"analyze options":         func(q string) *SemanticQuery { return AnalyzeQueryWithOptions(q, options) },
		"analyze context options": func(q string) *SemanticQuery { return AnalyzeQueryContextWithOptions(context.Background(), q, options) },
	}
}
