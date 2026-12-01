package leql_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	leql "github.com/craftedsignal/leql-parser"
)

type membershipFact struct {
	field string
	kind  leql.OperandKind
	value string
}
type membershipLiteral struct {
	source string
	kind   leql.OperandKind
	value  string
}

// Rapid7 defines IN as a shortcut for OR over equality predicates, and NOT IN
// as exclusion: https://docs.rapid7.com/insightidr/components-for-building-a-query/#comparison-operators
// Match facts below are independent symbolic equality atoms, not a model of
// backend numeric/string coercion, missing fields, or multivalue behavior.
// Typed atoms ensure a lost quote, comma, or numeric digit cannot pass merely
// because both parsed variants happen to make the same transformation.
func TestMembershipORTruthOracle(t *testing.T) {
	lists := [][]membershipLiteral{
		{{`1`, leql.OperandNumber, "1"}, {`"1"`, leql.OperandString, "1"}, {`"a,b"`, leql.OperandString, "a,b"}},
		{{`-2`, leql.OperandNumber, "-2"}, {`9007199254740993`, leql.OperandNumber, "9007199254740993"}, {`""`, leql.OperandString, ""}},
	}
	for listIndex, literals := range lists {
		var values, equalities []string
		for _, literal := range literals {
			values = append(values, literal.source)
			equalities = append(equalities, "k="+literal.source)
		}
		member := "k IN [" + strings.Join(values, ",") + "]"
		expanded := "(" + strings.Join(equalities, " OR ") + ")"
		forms := []struct {
			name, list, expanded string
			want                 func(bool, bool, bool) bool
		}{
			{"in", member, expanded, func(m, a, b bool) bool { return m }},
			{"not in", "k NOT IN [" + strings.Join(values, ",") + "]", "NOT " + expanded, func(m, a, b bool) bool { return !m }},
			{"nested", "(" + member + ` OR a="yes") AND b="yes"`, "(" + expanded + ` OR a="yes") AND b="yes"`, func(m, a, b bool) bool { return (m || a) && b }},
			{"nested not", "NOT ((" + member + ` OR a="yes") AND b="yes")`, "NOT ((" + expanded + ` OR a="yes") AND b="yes")`, func(m, a, b bool) bool { return !m && !a || !b }},
		}
		for _, form := range forms {
			t.Run(fmt.Sprintf("list%d/%s", listIndex, form.name), func(t *testing.T) {
				for _, predicate := range []string{form.list, form.expanded} {
					query := "where(" + predicate + ")"
					for api, parsed := range map[string]*leql.ParseResult{"extract": leql.ExtractConditions(query), "extract context": leql.ExtractConditionsContext(context.Background(), query)} {
						if len(parsed.Errors) > 0 {
							t.Fatalf("%s %s: %v", api, query, parsed.Errors)
						}
						for _, result := range []*leql.ParseResult{parsed, jsonRoundTrip(t, parsed)} {
							checkMembershipFacts(t, literals, form.want, func(facts map[membershipFact]bool) bool {
								return evalMembershipParse(t, result.Expression, result.Conditions, facts)
							})
						}
					}
					for api, semantic := range map[string]*leql.SemanticQuery{"analyze": leql.AnalyzeQuery(query), "analyze context": leql.AnalyzeQueryContext(context.Background(), query)} {
						if len(semantic.Errors) > 0 {
							t.Fatalf("%s %s: %v", api, query, semantic.Errors)
						}
						for _, result := range []*leql.SemanticQuery{semantic, jsonRoundTrip(t, semantic)} {
							checkMembershipFacts(t, literals, form.want, func(facts map[membershipFact]bool) bool { return evalMembershipSemantic(t, result.Expression, facts) })
						}
					}
				}
			})
		}
	}
}

func checkMembershipFacts(t *testing.T, literals []membershipLiteral, want func(bool, bool, bool) bool, actual func(map[membershipFact]bool) bool) {
	t.Helper()
	for mask := 0; mask < 1<<(len(literals)+2); mask++ {
		facts := map[membershipFact]bool{}
		member := false
		for i, literal := range literals {
			value := mask&(1<<i) != 0
			facts[membershipFact{"k", literal.kind, literal.value}] = value
			member = member || value
		}
		a, b := mask&(1<<len(literals)) != 0, mask&(1<<(len(literals)+1)) != 0
		facts[membershipFact{"a", leql.OperandString, "yes"}] = a
		facts[membershipFact{"b", leql.OperandString, "yes"}] = b
		if got, expected := actual(facts), want(member, a, b); got != expected {
			t.Fatalf("assignment %05b: got %t want %t", mask, got, expected)
		}
	}
}

func evalMembershipParse(t *testing.T, e *leql.ConditionExpression, conditions []leql.Condition, facts map[membershipFact]bool) bool {
	t.Helper()
	if e == nil {
		t.Fatal("missing extraction expression")
	}
	if e.Operator == leql.BooleanCondition {
		if e.ConditionIndex < 0 || e.ConditionIndex >= len(conditions) {
			t.Fatal("invalid condition index")
		}
		return evalMembershipLeaf(t, &conditions[e.ConditionIndex], facts)
	}
	values := make([]bool, len(e.Children))
	for i, child := range e.Children {
		values[i] = evalMembershipParse(t, child, conditions, facts)
	}
	return evalMembershipGroup(t, e.Operator, values)
}
func evalMembershipSemantic(t *testing.T, e *leql.SemanticExpression, facts map[membershipFact]bool) bool {
	t.Helper()
	if e == nil {
		t.Fatal("missing semantic expression")
	}
	if e.Operator == leql.BooleanCondition {
		return evalMembershipLeaf(t, e.Condition, facts)
	}
	values := make([]bool, len(e.Children))
	for i, child := range e.Children {
		values[i] = evalMembershipSemantic(t, child, facts)
	}
	return evalMembershipGroup(t, e.Operator, values)
}
func evalMembershipGroup(t *testing.T, op leql.BooleanOperator, values []bool) bool {
	t.Helper()
	if len(values) < 2 || (op != leql.BooleanAnd && op != leql.BooleanOr) {
		t.Fatalf("unexpected Boolean group: %s %v", op, values)
	}
	result := op == leql.BooleanAnd
	for _, value := range values {
		if op == leql.BooleanAnd {
			result = result && value
		} else {
			result = result || value
		}
	}
	return result
}
func evalMembershipLeaf(t *testing.T, c *leql.Condition, facts map[membershipFact]bool) bool {
	t.Helper()
	if c == nil || c.RHS == nil || c.CaseInsensitive || c.Loose {
		t.Fatalf("unsupported oracle condition: %+v", c)
	}
	match := func(value leql.Operand) bool {
		if (value.Kind != leql.OperandString && value.Kind != leql.OperandNumber) || value.Wrapper != "" || value.RegexFlags != "" || len(value.Items) > 0 {
			t.Fatalf("unsupported oracle operand: %+v", value)
		}
		result, ok := facts[membershipFact{c.Field, value.Kind, value.Value}]
		if !ok {
			t.Fatalf("unexpected equality atom: %s %+v", c.Field, value)
		}
		return result
	}
	var result bool
	switch c.Operator {
	case "=":
		result = match(*c.RHS)
	case "in":
		if c.RHS.Kind != leql.OperandList || len(c.RHS.Items) == 0 {
			t.Fatalf("invalid membership operand: %+v", c.RHS)
		}
		for _, item := range c.RHS.Items {
			value := match(item)
			result = result || value
		}
	default:
		t.Fatalf("unexpected oracle operator: %s", c.Operator)
	}
	if c.Negated {
		return !result
	}
	return result
}
