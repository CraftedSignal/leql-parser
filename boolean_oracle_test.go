package leql

import (
	"context"
	"testing"
)

// Rapid7 documents Boolean operators, precedence, and compound-key OR /
// ALL-key AND: https://docs.rapid7.com/insightidr/components-for-building-a-query/
// Adjacent comparisons and FROM/WHERE composition exercise parser extensions.
// The oracle's events have all three fields present, each scalar "yes" or "no".
// Expectations are authored independently of the parser's tree shape.
func TestBooleanExpressionsAgainstTruthTables(t *testing.T) {
	tests := []struct {
		query string
		want  func(a, b, c bool) bool
	}{
		{`where(a=yes OR b=yes AND c=yes)`, func(a, b, c bool) bool { return a || b && c }},
		{`where((a=yes OR b=yes) AND c=yes)`, func(a, b, c bool) bool { return (a || b) && c }},
		{`where(NOT (a=yes OR b=yes) AND c=yes)`, func(a, b, c bool) bool { return !a && !b && c }},
		{`where(NOT (a=yes AND (b=yes OR c=yes)))`, func(a, b, c bool) bool { return !a || (!b && !c) }},
		{`where(a=yes NOT b=yes OR c=yes)`, func(a, b, c bool) bool { return a && !b || c }},
		{`where(a=yes b=yes OR c=yes)`, func(a, b, c bool) bool { return a && b || c }},
		{`where(a,b=yes AND c=yes)`, func(a, b, c bool) bool { return (a || b) && c }},
		{`where(ALL(a,b)=yes OR c=yes)`, func(a, b, c bool) bool { return a && b || c }},
		{`where(NOT (a,b=yes) OR c=yes)`, func(a, b, c bool) bool { return (!a && !b) || c }},
		{`where(NOT (ALL(a,b)=yes) AND c=yes)`, func(a, b, c bool) bool { return (!a || !b) && c }},
		{`from(a=yes OR b=yes) where(NOT c=yes)`, func(a, b, c bool) bool { return (a || b) && !c }},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			for _, contextAPI := range []bool{false, true} {
				var parsed *ParseResult
				var semantic *SemanticQuery
				if contextAPI {
					parsed = ExtractConditionsContext(context.Background(), tt.query)
					semantic = AnalyzeQueryContext(context.Background(), tt.query)
				} else {
					parsed = ExtractConditions(tt.query)
					semantic = AnalyzeQuery(tt.query)
				}
				if len(parsed.Errors) != 0 || len(semantic.Errors) != 0 {
					t.Fatalf("context=%v parse=%v semantic=%v", contextAPI, parsed.Errors, semantic.Errors)
				}
				for mask := 0; mask < 8; mask++ {
					a, b, c := mask&1 != 0, mask&2 != 0, mask&4 != 0
					event := map[string]bool{"a": a, "b": b, "c": c}
					want := tt.want(a, b, c)
					gotParse := evalParsedTruth(t, parsed.Expression, parsed.Conditions, event)
					gotSemantic := evalSemanticTruth(t, semantic.Expression, event)
					if gotParse != want || gotSemantic != want {
						t.Errorf("context=%v a=%v b=%v c=%v: extraction=%v semantic=%v want=%v", contextAPI, a, b, c, gotParse, gotSemantic, want)
					}
				}
			}
		})
	}
}

func evalTruthCondition(t *testing.T, condition *Condition, event map[string]bool) bool {
	t.Helper()
	if condition == nil || condition.Operator != "=" || condition.Value != "yes" || condition.RHS == nil || condition.RHS.Kind != OperandString || condition.RHS.Value != "yes" {
		t.Fatalf("unexpected oracle condition: %+v", condition)
	}
	value, ok := event[condition.Field]
	if !ok {
		t.Fatalf("unknown oracle field: %+v", condition)
	}
	if condition.Negated {
		return !value
	}
	return value
}

func evalParsedTruth(t *testing.T, expr *ConditionExpression, conditions []Condition, event map[string]bool) bool {
	t.Helper()
	if expr == nil {
		t.Fatal("nil extraction expression")
	}
	switch expr.Operator {
	case BooleanCondition:
		if expr.ConditionIndex < 0 || expr.ConditionIndex >= len(conditions) {
			t.Fatalf("invalid condition index: %+v", expr)
		}
		return evalTruthCondition(t, &conditions[expr.ConditionIndex], event)
	case BooleanAnd, BooleanOr:
		if len(expr.Children) < 2 {
			t.Fatalf("invalid compound expression: %+v", expr)
		}
		result := expr.Operator == BooleanAnd
		for _, child := range expr.Children {
			value := evalParsedTruth(t, child, conditions, event)
			if expr.Operator == BooleanAnd {
				result = result && value
			} else {
				result = result || value
			}
		}
		return result
	default:
		t.Fatalf("unexpected extraction expression: %+v", expr)
		return false
	}
}

func evalSemanticTruth(t *testing.T, expr *SemanticExpression, event map[string]bool) bool {
	t.Helper()
	if expr == nil {
		t.Fatal("nil semantic expression")
	}
	switch expr.Operator {
	case BooleanCondition:
		return evalTruthCondition(t, expr.Condition, event)
	case BooleanAnd, BooleanOr:
		if len(expr.Children) < 2 {
			t.Fatalf("invalid compound expression: %+v", expr)
		}
		result := expr.Operator == BooleanAnd
		for _, child := range expr.Children {
			value := evalSemanticTruth(t, child, event)
			if expr.Operator == BooleanAnd {
				result = result && value
			} else {
				result = result || value
			}
		}
		return result
	default:
		t.Fatalf("unexpected semantic expression: %+v", expr)
		return false
	}
}
