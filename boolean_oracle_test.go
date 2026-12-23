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

// TestRetainedPositiveStringEqualityAgainstIndependentRows checks the public
// extraction and semantic APIs against the documented Rapid7 query. The event
// rows and expected results are authored independently of either expression
// tree; this covers only present scalar string values and positive equality.
func TestRetainedPositiveStringEqualityAgainstIndependentRows(t *testing.T) {
	const query = `where((city = London OR city = Dublin) AND action = login)`
	rows := []struct {
		event map[string]string
		want  bool
	}{
		{map[string]string{"city": "London", "action": "login"}, true},
		{map[string]string{"city": "Dublin", "action": "logout"}, false},
		{map[string]string{"city": "Dublin", "action": "login"}, true},
		{map[string]string{"city": "Paris", "action": "login"}, false},
		{map[string]string{"city": "London", "action": "logout"}, false},
	}

	parsed := ExtractConditions(query)
	if len(parsed.Errors) != 0 || parsed.ExpressionIncomplete || parsed.Expression == nil || len(parsed.Conditions) != 3 {
		t.Fatalf("incomplete or failed extraction: %+v", parsed)
	}
	semantic := AnalyzeQuery(query)
	if len(semantic.Errors) != 0 || semantic.ExpressionIncomplete || semantic.Expression == nil || len(semantic.Conditions) != 3 {
		t.Fatalf("incomplete or failed semantic analysis: %+v", semantic)
	}

	for i, row := range rows {
		if got := evalParsedStrings(t, parsed.Expression, parsed.Conditions, row.event); got != row.want {
			t.Errorf("row %d extraction: got %v, want %v (event=%v)", i, got, row.want, row.event)
		}
		if got := evalSemanticStrings(t, semantic.Expression, row.event); got != row.want {
			t.Errorf("row %d semantic: got %v, want %v (event=%v)", i, got, row.want, row.event)
		}
	}
}

func evalStringEquality(t *testing.T, condition *Condition, event map[string]string) bool {
	t.Helper()
	if condition == nil || condition.Operator != "=" || condition.Negated || condition.RHS == nil || condition.RHS.Kind != OperandString || condition.RHS.Wrapper != "" || len(condition.RHS.Items) != 0 {
		t.Fatalf("unexpected oracle condition (only positive string equality is modeled): %+v", condition)
	}
	left, ok := event[condition.Field]
	if !ok {
		t.Fatalf("unknown oracle field: %+v", condition)
	}
	return left == condition.RHS.Value
}

func evalParsedStrings(t *testing.T, expr *ConditionExpression, conditions []Condition, event map[string]string) bool {
	t.Helper()
	if expr == nil {
		t.Fatal("nil extraction expression")
	}
	switch expr.Operator {
	case BooleanCondition:
		if expr.ConditionIndex < 0 || expr.ConditionIndex >= len(conditions) {
			t.Fatalf("invalid condition index: %+v", expr)
		}
		return evalStringEquality(t, &conditions[expr.ConditionIndex], event)
	case BooleanAnd, BooleanOr:
		if len(expr.Children) < 2 {
			t.Fatalf("invalid compound expression: %+v", expr)
		}
		result := expr.Operator == BooleanAnd
		for _, child := range expr.Children {
			value := evalParsedStrings(t, child, conditions, event)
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

func evalSemanticStrings(t *testing.T, expr *SemanticExpression, event map[string]string) bool {
	t.Helper()
	if expr == nil {
		t.Fatal("nil semantic expression")
	}
	switch expr.Operator {
	case BooleanCondition:
		return evalStringEquality(t, expr.Condition, event)
	case BooleanAnd, BooleanOr:
		if len(expr.Children) < 2 {
			t.Fatalf("invalid compound expression: %+v", expr)
		}
		result := expr.Operator == BooleanAnd
		for _, child := range expr.Children {
			value := evalSemanticStrings(t, child, event)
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
