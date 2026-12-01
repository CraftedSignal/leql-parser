package leql

import (
	"context"
	"reflect"
	"testing"
)

func TestNegatedStringConditionsExposeEffectiveConnectors(t *testing.T) {
	cases := []struct {
		name, grouped, distributed string
		wantLogical                []string
		wantRHS                    []Operand
		wantExpression             BooleanOperator
	}{
		{
			name:           "scalar string operators",
			grouped:        `where(NOT (a CONTAINS "left" AND b ICONTAINS "right"))`,
			distributed:    `where(a NOT CONTAINS "left" OR b NOT ICONTAINS "right")`,
			wantLogical:    []string{"AND", "OR"},
			wantRHS:        []Operand{{Kind: OperandString, Value: "left"}, {Kind: OperandString, Value: "right"}},
			wantExpression: BooleanOr,
		},
		{
			name:        "list string operators",
			grouped:     `where(NOT (a STARTS-WITH-ANY ["pre", "alt"] AND b CONTAINS-ALL ["one", "two"]))`,
			distributed: `where(a NOT STARTS-WITH-ANY ["pre", "alt"] OR b NOT CONTAINS-ALL ["one", "two"])`,
			wantLogical: []string{"AND", "OR"},
			wantRHS: []Operand{
				{Kind: OperandList, Items: []Operand{{Kind: OperandString, Value: "pre"}, {Kind: OperandString, Value: "alt"}}},
				{Kind: OperandList, Items: []Operand{{Kind: OperandString, Value: "one"}, {Kind: OperandString, Value: "two"}}},
			},
			wantExpression: BooleanOr,
		},
		{
			name:           "repeated predicate occurrences",
			grouped:        `where(NOT (a CONTAINS "same" AND a CONTAINS "same"))`,
			distributed:    `where(a NOT CONTAINS "same" OR a NOT CONTAINS "same")`,
			wantLogical:    []string{"AND", "OR"},
			wantRHS:        []Operand{{Kind: OperandString, Value: "same"}, {Kind: OperandString, Value: "same"}},
			wantExpression: BooleanOr,
		},
		{
			name:        "nested mixed grouping",
			grouped:     `where(NOT (a CONTAINS "x" OR (b ISTARTS-WITH "pre" AND c ICONTAINS-ANY ["foo", "bar"])))`,
			distributed: `where(a NOT CONTAINS "x" AND (b NOT ISTARTS-WITH "pre" OR c NOT ICONTAINS-ANY ["foo", "bar"]))`,
			wantLogical: []string{"AND", "AND", "OR"},
			wantRHS: []Operand{
				{Kind: OperandString, Value: "x"},
				{Kind: OperandString, Value: "pre"},
				{Kind: OperandList, Items: []Operand{{Kind: OperandString, Value: "foo"}, {Kind: OperandString, Value: "bar"}}},
			},
			wantExpression: BooleanAnd,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, api := range []struct {
				name  string
				parse func(string) ([]Condition, any, []string)
			}{
				{"extract", func(q string) ([]Condition, any, []string) {
					r := ExtractConditions(q)
					return r.Conditions, r.Expression, r.Errors
				}},
				{"extract context", func(q string) ([]Condition, any, []string) {
					r := ExtractConditionsContext(context.Background(), q)
					return r.Conditions, r.Expression, r.Errors
				}},
				{"analyze", func(q string) ([]Condition, any, []string) {
					r := AnalyzeQuery(q)
					return r.Conditions, r.Expression, r.Errors
				}},
				{"analyze context", func(q string) ([]Condition, any, []string) {
					r := AnalyzeQueryContext(context.Background(), q)
					return r.Conditions, r.Expression, r.Errors
				}},
			} {
				t.Run(api.name, func(t *testing.T) {
					grouped, groupedExpr, groupedErrors := api.parse(tc.grouped)
					distributed, distributedExpr, distributedErrors := api.parse(tc.distributed)
					if len(groupedErrors) != 0 || len(distributedErrors) != 0 {
						t.Fatalf("unexpected errors: grouped=%v distributed=%v", groupedErrors, distributedErrors)
					}
					if !reflect.DeepEqual(grouped, distributed) || !reflect.DeepEqual(groupedExpr, distributedExpr) {
						t.Fatalf("equivalent negations differ:\n grouped=%+v expr=%+v\n distributed=%+v expr=%+v", grouped, groupedExpr, distributed, distributedExpr)
					}
					if len(grouped) != len(tc.wantLogical) {
						t.Fatalf("got %d conditions, want %d", len(grouped), len(tc.wantLogical))
					}
					for i, condition := range grouped {
						if !condition.Negated || condition.LogicalOp != tc.wantLogical[i] {
							t.Errorf("condition %d polarity/connective = (%v, %q), want (true, %q)", i, condition.Negated, condition.LogicalOp, tc.wantLogical[i])
						}
						if !reflect.DeepEqual(condition.RHS, &tc.wantRHS[i]) {
							t.Errorf("condition %d typed operand = %+v, want %+v", i, condition.RHS, tc.wantRHS[i])
						}
					}
					if got := expressionOperator(groupedExpr); got != tc.wantExpression {
						t.Fatalf("expression root = %+v, want %s", groupedExpr, tc.wantExpression)
					}
				})
			}
		})
	}
}

func TestSynchronizeLogicalOpsRejectsReorderedConditionLeaves(t *testing.T) {
	extractor := &conditionExtractor{
		conditions: []Condition{
			{LogicalOp: "AND"},
			{LogicalOp: "AND"},
		},
		expression: &ConditionExpression{
			Operator: BooleanOr,
			Children: []*ConditionExpression{
				conditionIndexExpression(1),
				conditionIndexExpression(0),
			},
		},
	}

	extractor.synchronizeLogicalOps()

	for index, condition := range extractor.conditions {
		if condition.LogicalOp != "AND" {
			t.Errorf("condition %d connector changed to %q for reordered expression", index, condition.LogicalOp)
		}
	}
}

func TestSynchronizeLogicalOpsChargesWorkBeforeMutating(t *testing.T) {
	limits := defaultParseLimits()
	limits.maxWork = 0
	budget, cancel := newParseBudget(context.Background(), limits)
	defer cancel()
	extractor := &conditionExtractor{
		budget: budget,
		conditions: []Condition{
			{LogicalOp: "OR"},
		},
		expression: conditionIndexExpression(0),
	}

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		extractor.synchronizeLogicalOps()
	}()
	if _, ok := recovered.(budgetAbort); !ok {
		t.Fatalf("expected work-budget abort, got %v", recovered)
	}
	if got := extractor.conditions[0].LogicalOp; got != "OR" {
		t.Fatalf("condition changed to %q before temporary allocation budget passed", got)
	}
}

func expressionOperator(expression any) BooleanOperator {
	switch expression := expression.(type) {
	case *ConditionExpression:
		if expression != nil {
			return expression.Operator
		}
	case *SemanticExpression:
		if expression != nil {
			return expression.Operator
		}
	}
	return ""
}
