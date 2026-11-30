package leql

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestNumericKeywordSearchMatchesKeywordSemantics(t *testing.T) {
	tests := []struct {
		query string
		want  []literalLeaf
	}{
		{query: `where(42)`, want: []literalLeaf{{Operator: "keyword", Value: "42", LogicalOp: "AND"}}},
		{query: `where(-42)`, want: []literalLeaf{{Operator: "keyword", Value: "-42", LogicalOp: "AND"}}},
		{query: `where(NOT 42)`, want: []literalLeaf{{Operator: "keyword", Value: "42", Negated: true, LogicalOp: "AND"}}},
		{query: `where(Amazon OR NOT 42)`, want: []literalLeaf{
			{Operator: "keyword", Value: "Amazon", LogicalOp: "AND"},
			{Operator: "keyword", Value: "42", Negated: true, LogicalOp: "OR"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			ctx := context.Background()
			results := []struct {
				name       string
				conditions []Condition
				errors     []string
			}{
				{name: "extract", conditions: ExtractConditions(tt.query).Conditions, errors: ExtractConditions(tt.query).Errors},
				{name: "extract context", conditions: ExtractConditionsContext(ctx, tt.query).Conditions, errors: ExtractConditionsContext(ctx, tt.query).Errors},
				{name: "analyze", conditions: AnalyzeQuery(tt.query).Conditions, errors: AnalyzeQuery(tt.query).Errors},
				{name: "analyze context", conditions: AnalyzeQueryContext(ctx, tt.query).Conditions, errors: AnalyzeQueryContext(ctx, tt.query).Errors},
			}
			for _, result := range results {
				if len(result.errors) != 0 {
					t.Fatalf("%s errors: %v", result.name, result.errors)
				}
				data, err := json.Marshal(result.conditions)
				if err != nil {
					t.Fatal(err)
				}
				var got []literalLeaf
				if err := json.Unmarshal(data, &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("%s conditions = %+v, want %+v", result.name, got, tt.want)
				}
			}
		})
	}
}

func TestBareVariableUsesUnfieldedKeyphraseSearch(t *testing.T) {
	variable := Operand{Kind: OperandVariable, Value: "${single_low_cost_vpn}"}
	tests := []struct {
		query string
		want  []Condition
		loose bool
	}{
		{
			query: `where(${single_low_cost_vpn})`,
			want:  []Condition{{Field: "", Operator: "keyphrase", Value: "${single_low_cost_vpn}", RHS: &variable, LogicalOp: "AND"}},
		},
		{
			query: `where(NOT ${single_low_cost_vpn})`,
			want:  []Condition{{Field: "", Operator: "keyphrase", Value: "${single_low_cost_vpn}", RHS: &variable, Negated: true, LogicalOp: "AND"}},
		},
		{
			query: `where(${single_low_cost_vpn} OR NOT Amazon, LOOSE)`,
			want: []Condition{
				{Loose: true, Field: "", Operator: "keyphrase", Value: "${single_low_cost_vpn}", RHS: &variable, LogicalOp: "AND"},
				{Loose: true, Field: "", Operator: "keyword", Value: "Amazon", Negated: true, LogicalOp: "OR"},
			},
			loose: true,
		},
		{
			query: `where("${single_low_cost_vpn}")`,
			want:  []Condition{{Field: "", Operator: "keyword", Value: "${single_low_cost_vpn}", LogicalOp: "AND"}},
		},
		{
			query: `where(geoip_organization=${single_low_cost_vpn})`,
			want:  []Condition{{Field: "geoip_organization", Operator: "=", Value: "${single_low_cost_vpn}", RHS: &variable, LogicalOp: "AND"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			ctx := context.Background()
			results := []struct {
				name       string
				conditions []Condition
				loose      bool
				errors     []string
			}{
				{name: "extract", conditions: ExtractConditions(tt.query).Conditions, loose: ExtractConditions(tt.query).Loose, errors: ExtractConditions(tt.query).Errors},
				{name: "extract context", conditions: ExtractConditionsContext(ctx, tt.query).Conditions, loose: ExtractConditionsContext(ctx, tt.query).Loose, errors: ExtractConditionsContext(ctx, tt.query).Errors},
				{name: "analyze", conditions: AnalyzeQuery(tt.query).Conditions, loose: AnalyzeQuery(tt.query).Loose, errors: AnalyzeQuery(tt.query).Errors},
				{name: "analyze context", conditions: AnalyzeQueryContext(ctx, tt.query).Conditions, loose: AnalyzeQueryContext(ctx, tt.query).Loose, errors: AnalyzeQueryContext(ctx, tt.query).Errors},
			}
			for _, result := range results {
				if len(result.errors) != 0 {
					t.Fatalf("%s errors: %v", result.name, result.errors)
				}
				if result.loose != tt.loose || !reflect.DeepEqual(result.conditions, tt.want) {
					t.Errorf("%s loose=%t conditions=%+v, want loose=%t conditions=%+v", result.name, result.loose, result.conditions, tt.loose, tt.want)
				}
				data, err := json.Marshal(result.conditions)
				if err != nil {
					t.Fatal(err)
				}
				var got []Condition
				if err := json.Unmarshal(data, &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("%s JSON conditions=%+v, want %+v", result.name, got, tt.want)
				}
			}
		})
	}
}
