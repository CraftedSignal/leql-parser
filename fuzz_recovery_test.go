package leql

import (
	"context"
	"strings"
	"testing"
)

func fuzzErrorsHaveRecoveredParserPanic(errors []string) bool {
	for _, diagnostic := range errors {
		// Match only the reserved diagnostic item prefix, never echoed input.
		if strings.HasPrefix(diagnostic, "parser panic: ") {
			return true
		}
	}
	return false
}

// A recovered internal panic must fail mutation even though public parsing
// deliberately returns a nonnil result instead of propagating the panic.
func TestFuzzDetectorRejectsRecoveredParserPanic(t *testing.T) {
	recovered := ExtractConditionsContext(panicDeadlineContext{context.Background()}, `where(x=1)`)
	if recovered == nil || len(recovered.Errors) == 0 {
		t.Fatalf("public recovery did not produce diagnostic: %+v", recovered)
	}
	if !fuzzErrorsHaveRecoveredParserPanic(recovered.Errors) {
		t.Fatalf("fuzz detector accepted public panic recovery: %+v", recovered)
	}
}

func TestFuzzDetectorAllowsExpectedFailures(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	limits := defaultParseLimits()
	limits.maxWork = 1
	for name, result := range map[string]*ParseResult{
		"valid":         ExtractConditions(`where(x=1)`),
		"malformed":     ExtractConditions(`where(`),
		"canceled":      ExtractConditionsContext(ctx, `where(x=1)`),
		"limited":       extractConditionsContext(context.Background(), `where(x=1)`, limits),
		"echoed_marker": {Errors: []string{`line 1: unexpected input 'parser panic: echoed query'`}},
	} {
		t.Run(name, func(t *testing.T) {
			if result == nil || (name != "valid" && len(result.Errors) == 0) {
				t.Fatalf("expected control result/diagnostic: %+v", result)
			}
			if fuzzErrorsHaveRecoveredParserPanic(result.Errors) {
				t.Fatalf("fuzz detector rejected ordinary result: %+v", result)
			}
		})
	}
}

// Deadline panics while the public context/options boundary creates its budget.
// This exercises actual recovery, not a panic injected inside semantic conversion.
func TestFuzzDetectorRejectsRecoveredSemanticOptionsPanic(t *testing.T) {
	ctx := panicDeadlineContext{context.Background()}
	options := Options{KnownFields: []string{"status", "hostname"}}
	extracted := ExtractConditionsContextWithOptions(ctx, `where(status)`, options)
	semantic := AnalyzeQueryContext(ctx, `where(status)`)
	semanticOptions := AnalyzeQueryContextWithOptions(ctx, `where(status)`, options)
	if extracted == nil || semantic == nil || semanticOptions == nil {
		t.Fatal("public recovery returned nil")
	}
	for name, errors := range map[string][]string{
		"extraction_options": extracted.Errors,
		"semantic":           semantic.Errors,
		"semantic_options":   semanticOptions.Errors,
	} {
		t.Run(name, func(t *testing.T) {
			if len(errors) != 1 || !fuzzErrorsHaveRecoveredParserPanic(errors) {
				t.Fatalf("fuzz detector accepted public panic recovery: %v", errors)
			}
		})
	}
}

func TestFuzzDetectorAllowsSemanticOptionsExpectedFailures(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	options := Options{KnownFields: []string{"status", "hostname"}}
	limits := defaultParseLimits()
	limits.maxWork = 1
	for name, result := range map[string]*SemanticQuery{
		"valid":         AnalyzeQueryWithOptions(`where(status)`, options),
		"malformed":     AnalyzeQueryWithOptions(`where(`, options),
		"canceled":      AnalyzeQueryContextWithOptions(ctx, `where(status)`, options),
		"limited":       analyzeQueryContextWithOptions(context.Background(), `where(status)`, limits, options),
		"echoed_marker": {Errors: []string{`line 1: unexpected input 'parser panic: echoed query'`}},
	} {
		t.Run(name, func(t *testing.T) {
			if result == nil || (name != "valid" && len(result.Errors) == 0) {
				t.Fatalf("expected control result/diagnostic: %+v", result)
			}
			if fuzzErrorsHaveRecoveredParserPanic(result.Errors) {
				t.Fatalf("fuzz detector rejected ordinary semantic result: %+v", result)
			}
		})
	}
}

// Authored leaf roles and topology establish bounded shape evidence for the
// exact schema/queries in the native fuzz seeds, independently of extraction.
func TestFuzzKnownFieldSeedsReachSemanticOptions(t *testing.T) {
	tests := []struct {
		query                     string
		fields, operators, values []string
	}{
		{`where(status)`, []string{"status"}, []string{"exists"}, []string{""}},
		{`where(hostname /error/)`, []string{"hostname"}, []string{"=~"}, []string{"error"}},
		{`where("hostname" /error/)`, []string{"", ""}, []string{"keyword", "regex"}, []string{"hostname", "error"}},
		{`where(hostname AND /error/)`, []string{"hostname", ""}, []string{"exists", "regex"}, []string{"", "error"}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			result := AnalyzeQueryWithOptions(tt.query, Options{KnownFields: []string{"status", "hostname"}})
			if result == nil || len(result.Errors) != 0 || len(result.Conditions) != len(tt.fields) || result.Expression == nil {
				t.Fatalf("expected complete semantic seed result: %+v", result)
			}
			leaves := []*SemanticExpression{result.Expression}
			if len(tt.fields) == 2 {
				if result.Expression.Operator != BooleanAnd || result.Expression.Condition != nil || len(result.Expression.Children) != 2 {
					t.Fatalf("expected AND of two independent leaves: %+v", result.Expression)
				}
				leaves = result.Expression.Children
			}
			for i, leaf := range leaves {
				if leaf == nil || leaf.Operator != BooleanCondition || len(leaf.Children) != 0 || leaf.Condition != &result.Conditions[i] {
					t.Fatalf("leaf %d does not reference its converted condition: %+v", i, leaf)
				}
				c := leaf.Condition
				if c.Field != tt.fields[i] || c.Operator != tt.operators[i] || c.Value != tt.values[i] || c.Negated {
					t.Fatalf("leaf %d: got %+v; want field=%q operator=%q value=%q", i, c, tt.fields[i], tt.operators[i], tt.values[i])
				}
			}
		})
	}
}
