package leql

import (
	"reflect"
	"testing"
)

// Rapid7 documents signed integers, floating-point values and scientific notation:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/#numbers
func TestExplicitPositiveNumericOperands(t *testing.T) {
	for _, value := range []string{"+42", "+3.1415", "+6.0221409e+23", "+1e-03"} {
		t.Run(value, func(t *testing.T) {
			want := &Operand{Kind: OperandNumber, Value: value}
			for _, query := range []string{"where(n=" + value + ")", "where(n>" + value + ")"} {
				extraction, semantic := ExtractConditions(query), AnalyzeQuery(query)
				for name, r := range map[string]struct {
					conditions []Condition
					errors     []string
				}{"extract": {extraction.Conditions, extraction.Errors}, "analyze": {semantic.Conditions, semantic.Errors}} {
					if len(r.errors) != 0 || len(r.conditions) != 1 {
						t.Fatalf("%s %s: conditions=%+v errors=%v", name, query, r.conditions, r.errors)
					}
					if r.conditions[0].Value != value || !reflect.DeepEqual(r.conditions[0].RHS, want) {
						t.Fatalf("%s %s: condition=%+v RHS=%+v", name, query, r.conditions[0], r.conditions[0].RHS)
					}
				}
			}
		})
	}
}

func TestExplicitPositiveNumbersPreserveListAndQuotedKinds(t *testing.T) {
	requireTypedConditions(t, `where(n IN [+42,"+42",-42,42,+1e-3])`, []Operand{{
		Kind: OperandList,
		Items: []Operand{
			{Kind: OperandNumber, Value: "+42"},
			{Kind: OperandString, Value: "+42"},
			{Kind: OperandNumber, Value: "-42"},
			{Kind: OperandNumber, Value: "42"},
			{Kind: OperandNumber, Value: "+1e-3"},
		},
	}}, "")
}

func TestNumericSignsRequireSingleSignAndDigits(t *testing.T) {
	for _, query := range []string{`where(n=+)`, `where(n=++42)`, `where(n=+-42)`, `where(n=+word)`, `where(n=+1e)`, `where(n=+42foo)`, `where(n=+10MB)`, `where(n=+1e-)`, `where(n=+42.foo)`, `where(n=+1e+3foo)`, `where(n=+6.02e+23MB)`, `where(n=+42/foo/)`, `where(n=+42"foo")`, `where(n=+42(foo))`, `where(label="é" AND n=+42/foo/)`} {
		if result := ExtractConditions(query); len(result.Errors) == 0 {
			t.Errorf("accepted malformed signed number %q", query)
		}
		if result := AnalyzeQuery(query); len(result.Errors) == 0 {
			t.Errorf("analysis accepted malformed signed number %q", query)
		}
	}
}

func TestPositiveNumericWhitespaceAdjacency(t *testing.T) {
	for _, query := range []string{`where(n=+42 /foo/)`, `where(n=+42 "foo")`, `where(n=+42 (foo))`} {
		extracted, semantic := ExtractConditions(query), AnalyzeQuery(query)
		if len(extracted.Errors) != 0 || len(semantic.Errors) != 0 || len(extracted.Conditions) != 2 || len(semantic.Conditions) != 2 {
			t.Fatalf("whitespace adjacency %q: extract=%+v semantic=%+v", query, extracted, semantic)
		}
		if extracted.Conditions[0].RHS == nil || extracted.Conditions[0].RHS.Kind != OperandNumber || extracted.Conditions[0].RHS.Value != "+42" {
			t.Fatalf("positive operand changed: %+v", extracted.Conditions[0])
		}
	}
}
