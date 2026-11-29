package leql

import (
	"context"
	"reflect"
	"testing"
)

// Rapid7 documents these functions and aliases at:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
// The remaining field/optional-field forms are accepted by our grammar and
// must retain their arguments too, without implying vendor runtime support.
func TestCalculationMetadataAcrossAPIs(t *testing.T) {
	cases := []struct{ query, want string }{
		{"count", "count()"},
		{"bytes", "bytes()"},
		{"sum:total", "sum(total)"},
		{"average:total", "avg(total)"},
		{"unique:total", "distinct_count(total)"},
		{"min:total", "min(total)"},
		{"max:total", "max(total)"},
		{"count:total", "count(total)"},
		{"bytes:total", "bytes(total)"},
		{"standarddeviation:outgoing_bytes", "stddev(outgoing_bytes)"},
		{"sD:outgoing_bytes", "stddev(outgoing_bytes)"},
		{"pctl(95):total", "percentile(total,95)"},
		{"PeRcEnTiLe(95):total", "percentile(total,95)"},
		{"pctl(95)", "percentile(95)"},
		{"percentile(95)", "percentile(95)"},
		{"percentile(99.12345678901234567890):\"response.time\"", "percentile(response.time,99.12345678901234567890)"},
		{"pctl(+9.5e1):total", "percentile(total,+9.5e1)"},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			query := "where(status=200) groupby(host) calculate(" + tc.query + ")"
			ctx := context.Background()
			extracted := []*ParseResult{
				ExtractConditions(query), ExtractConditionsContext(ctx, query),
				ExtractConditionsWithOptions(query, Options{}), ExtractConditionsContextWithOptions(ctx, query, Options{}),
			}
			for i, result := range extracted {
				if len(result.Errors) != 0 {
					t.Fatalf("extraction API %d errors: %v", i, result.Errors)
				}
				if got := result.ComputedFields["calculate"]; got != tc.want {
					t.Errorf("extraction API %d calculation = %q, want %q", i, got, tc.want)
				}
				if len(result.Conditions) != 1 || result.Conditions[0].Field != "status" || result.Conditions[0].Value != "200" {
					t.Errorf("extraction API %d lost predicate: %+v", i, result.Conditions)
				}
				if !reflect.DeepEqual(result.GroupByFields, []string{"host"}) || !IsStatisticalQuery(result) {
					t.Errorf("extraction API %d lost statistical metadata: %+v", i, result)
				}
			}
			semantic := []*SemanticQuery{AnalyzeQuery(query), AnalyzeQueryContext(ctx, query), AnalyzeQueryWithOptions(query, Options{}), AnalyzeQueryContextWithOptions(ctx, query, Options{})}
			for i, result := range semantic {
				if len(result.Errors) != 0 {
					t.Fatalf("semantic API %d errors: %v", i, result.Errors)
				}
				if got := result.ComputedFields["calculate"]; got != tc.want {
					t.Errorf("semantic API %d calculation = %q, want %q", i, got, tc.want)
				}
				if len(result.Conditions) != 1 || result.Conditions[0].Field != "status" || !reflect.DeepEqual(result.GroupByFields, []string{"host"}) {
					t.Errorf("semantic API %d lost query metadata: %+v", i, result)
				}
			}
		})
	}
}
