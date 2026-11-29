package leql

import (
	"context"
	"reflect"
	"testing"
)

// Rapid7's LEQL query documentation specifies up to five groupby fields:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
func TestGroupbyFieldLimitAcrossAPIs(t *testing.T) {
	cases := []struct {
		name, fields string
		want         []string
		diagnostic   bool
	}{
		{"one", "host", []string{"host"}, false},
		{"five", "a,b,c,d,e", []string{"a", "b", "c", "d", "e"}, false},
		{"six", "a,b,c,d,e,f", []string{"a", "b", "c", "d", "e", "f"}, true},
		{"quoted comma at limit", `"a,b",c,d,e,f`, []string{"a,b", "c", "d", "e", "f"}, false},
		{"quoted comma over limit", `"a,b",c,d,e,f,g`, []string{"a,b", "c", "d", "e", "f", "g"}, true},
		{"authored repeated fields", "a,a,a,a,a,a", []string{"a", "a", "a", "a", "a", "a"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			query := "where(status=200) groupby(" + tc.fields + ") calculate(sum:bytes_sent)"
			ctx := context.Background()
			check := func(api string, errors, fields, commands []string, computed map[string]string, conditions []Condition, hasExpression bool) {
				t.Helper()
				var wantErrors []string
				if tc.diagnostic {
					wantErrors = []string{"groupby supports at most 5 fields"}
				}
				if len(errors) != len(wantErrors) || (tc.diagnostic && errors[0] != wantErrors[0]) {
					t.Errorf("%s errors = %v, want %v", api, errors, wantErrors)
				}
				if !reflect.DeepEqual(fields, tc.want) {
					t.Errorf("%s fields = %q, want %q", api, fields, tc.want)
				}
				if !reflect.DeepEqual(commands, []string{"where", "groupby", "calculate"}) || computed["calculate"] != "sum(bytes_sent)" {
					t.Errorf("%s lost metadata: commands=%v computed=%v", api, commands, computed)
				}
				if !hasExpression || len(conditions) != 1 || conditions[0].Field != "status" || conditions[0].Value != "200" {
					t.Errorf("%s lost predicate: %+v", api, conditions)
				}
			}
			for name, result := range map[string]*ParseResult{
				"extract": ExtractConditions(query), "extract context": ExtractConditionsContext(ctx, query),
				"extract options": ExtractConditionsWithOptions(query, Options{}), "extract context options": ExtractConditionsContextWithOptions(ctx, query, Options{}),
			} {
				check(name, result.Errors, result.GroupByFields, result.Commands, result.ComputedFields, result.Conditions, result.Expression != nil)
			}
			for name, result := range map[string]*SemanticQuery{
				"semantic": AnalyzeQuery(query), "semantic context": AnalyzeQueryContext(ctx, query),
				"semantic options": AnalyzeQueryWithOptions(query, Options{}), "semantic context options": AnalyzeQueryContextWithOptions(ctx, query, Options{}),
			} {
				check(name, result.Errors, result.GroupByFields, result.Commands, result.ComputedFields, result.Conditions, result.Expression != nil)
			}
		})
	}
}
