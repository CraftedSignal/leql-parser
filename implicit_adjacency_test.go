package leql

import (
	"context"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
)

func TestImplicitAdjacencyRequiresWhitespace(t *testing.T) {
	for _, q := range []string{`where(a=42"foo")`, `where(a=foo"bar")`, `where(a="foo""bar")`, `where(a=42(foo))`, `where(a=foo/bar/)`, `where((a=42)(b=1)/x/)`, `where(a=foo\ bar"baz")`, `FROM(a=42"foo") WHERE(b=1)`, "where(中=42\"foo\")"} {
		for api, parse := range exclusionParseAPIs() {
			r := parse(q)
			if len(r.Errors) == 0 || !r.ExpressionIncomplete || r.Expression != nil || len(r.Conditions) == 0 || (strings.HasPrefix(q, "FROM") && r.From != nil) {
				t.Errorf("%s %s: %+v", api, q, r)
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			r := analyze(q)
			if len(r.Errors) == 0 || !r.ExpressionIncomplete || r.Expression != nil {
				t.Errorf("%s %s: %+v", api, q, r)
			}
		}
	}
}

func TestImplicitAdjacencyValidControls(t *testing.T) {
	for _, q := range []string{`where(a=42 "foo")`, `where(a=foo "bar")`, `where(a="foo" "bar")`, `where(a=42 (foo))`, `where(a=foo /bar/)`, `where(a/x/)`, `where(a=42 b/x/)`, `where((a=42) (b=1) /x/)`, `where(a=foo\ bar baz)`, `where(a IN ["foo","bar",42])`, `where(a=42 AND(b=1)OR(c=2))`, "where(a=42\t\n\r\"foo\")", `where(a=foo\"bar)`, `where(a=42) sort(desc)`} {
		for api, parse := range exclusionParseAPIs() {
			r := parse(q)
			if len(r.Errors) != 0 || r.ExpressionIncomplete || r.Expression == nil {
				t.Errorf("%s %s: %+v", api, q, r)
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			r := analyze(q)
			if len(r.Errors) != 0 || r.ExpressionIncomplete || r.Expression == nil {
				t.Errorf("%s %s: %+v", api, q, r)
			}
		}
	}
}

func TestImplicitAdjacencyUnicodeDiagnostic(t *testing.T) {
	r := ExtractConditions("WHERE(中=42\"foo\")")
	if len(r.Errors) == 0 || !strings.Contains(strings.Join(r.Errors, " "), "1:10") {
		t.Fatalf("diagnostic must use original rune position: %v", r.Errors)
	}
}

func TestImplicitAdjacencyCancellationAndBudget(t *testing.T) {
	q := `where(a=42"foo")`
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, r := range map[string]any{"extract": ExtractConditionsContext(ctx, q), "analyze": AnalyzeQueryContext(ctx, q), "extract options": ExtractConditionsContextWithOptions(ctx, q, Options{}), "analyze options": AnalyzeQueryContextWithOptions(ctx, q, Options{})} {
		assertSourceCompletenessFailure(t, name, r)
	}
	limits := defaultParseLimits()
	limits.maxWork = 1
	assertSourceCompletenessFailure(t, "extract", extractConditionsContext(context.Background(), q, limits))
	assertSourceCompletenessFailure(t, "analyze", analyzeQueryContext(context.Background(), q, limits))
}

func TestImplicitAdjacencyValidationUsesBudget(t *testing.T) {
	parser := NewLEQLParser(antlr.NewCommonTokenStream(NewLEQLLexer(antlr.NewInputStream(`where(a=42"foo")`)), antlr.TokenDefaultChannel))
	tree := parser.Query()
	for _, kind := range []string{"work", "output", "cancel"} {
		t.Run(kind, func(t *testing.T) {
			limits := defaultParseLimits()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch kind {
			case "work":
				limits.maxWork = 1
			case "output":
				limits.maxOutputItems = 0
			case "cancel":
				cancel()
			}
			budget, stop := newParseBudget(ctx, limits)
			defer stop()
			extractor := &conditionExtractor{budget: budget}
			defer func() {
				if _, ok := recover().(budgetAbort); !ok {
					t.Fatal("expected bounded adjacency validation abort")
				}
				if len(extractor.errors) != 0 {
					t.Fatal("retained partial diagnostic")
				}
			}()
			extractor.validateImplicitAdjacency(tree)
		})
	}
}
