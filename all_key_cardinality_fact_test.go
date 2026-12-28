package leql

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

type allKeyCardinalityFactCase struct {
	name      string
	singleton string
	twoKey    string
	operator  string
	value     string
	wrapper   OperandWrapper
	list      bool
	ip        bool
}

// Expected fields/operators are authored from the six public ALL predicate
// forms. They are not derived from either parser tree or candidate extraction.
func allKeyCardinalityFactCases() []allKeyCardinalityFactCase {
	return []allKeyCardinalityFactCase{
		{"comparison", `where(ALL(a)="x")`, `where(ALL(a,b)="x")`, "=", "x", "", false, false},
		{"ip", `where(ALL(a)=IP(10.0.0.0/8))`, `where(ALL(a,b)=IP(10.0.0.0/8))`, "cidr", "10.0.0.0/8", OperandIP, false, true},
		{"set", `where(ALL(a) IN [x,y])`, `where(ALL(a,b) IN [x,y])`, "in", "", "", true, false},
		{"string", `where(ALL(a) CONTAINS "x")`, `where(ALL(a,b) CONTAINS "x")`, "contains", "x", "", false, false},
		{"list-string", `where(ALL(a) CONTAINS-ANY ["x","y"])`, `where(ALL(a,b) CONTAINS-ANY ["x","y"])`, "contains_any", "", "", true, false},
		{"nocase", `where(ALL(a)=NOCASE("x"))`, `where(ALL(a,b)=NOCASE("x"))`, "=", "x", OperandNoCase, false, false},
	}
}

type allKeyCardinalityPublicPair struct {
	name string
	raw  *ParseResult
	sem  *SemanticQuery
}

func allKeyCardinalityPublicResults(query string) []allKeyCardinalityPublicPair {
	ctx := context.Background()
	options := Options{KnownFields: []string{"a", "b", "good", "source", "status"}}
	return []allKeyCardinalityPublicPair{
		{"default", ExtractConditions(query), AnalyzeQuery(query)},
		{"context", ExtractConditionsContext(ctx, query), AnalyzeQueryContext(ctx, query)},
		{"options", ExtractConditionsWithOptions(query, options), AnalyzeQueryWithOptions(query, options)},
		{"context-options", ExtractConditionsContextWithOptions(ctx, query, options), AnalyzeQueryContextWithOptions(ctx, query, options)},
	}
}

func requireAllKeyCardinalityFact(t *testing.T, result any, want bool) {
	t.Helper()
	v := reflect.ValueOf(result)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		t.Fatalf("result is not a nonnil pointer: %T", result)
	}
	field := v.Elem().FieldByName("AllKeyCardinalityRejected")
	if !field.IsValid() || field.Kind() != reflect.Bool {
		t.Errorf("%T does not expose bool AllKeyCardinalityRejected", result)
		return
	}
	if got := field.Bool(); got != want {
		t.Errorf("%T AllKeyCardinalityRejected=%v, want %v", result, got, want)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	raw, present := wire["all_key_cardinality_rejected"]
	if want {
		var got bool
		if !present || json.Unmarshal(raw, &got) != nil || !got {
			t.Errorf("%T JSON does not carry true all_key_cardinality_rejected: %s", result, data)
		}
	} else if present {
		t.Errorf("%T JSON should omit false all_key_cardinality_rejected: %s", result, data)
	}
}

func requireRejectedAllKeyCardinality(t *testing.T, pair allKeyCardinalityPublicPair, query string) {
	t.Helper()
	for _, result := range []any{pair.raw, pair.sem} {
		requireAllKeyCardinalityFact(t, result, true)
	}
	wantErrors := []string{"ALL requires at least two keys"}
	if !reflect.DeepEqual(pair.raw.Errors, wantErrors) || !reflect.DeepEqual(pair.sem.Errors, wantErrors) {
		t.Errorf("%s %s errors raw=%q semantic=%q, want exactly %q", pair.name, query, pair.raw.Errors, pair.sem.Errors, wantErrors)
	}
	if !pair.raw.ExpressionIncomplete || !pair.sem.ExpressionIncomplete || pair.raw.Expression != nil || pair.sem.Expression != nil {
		t.Errorf("%s %s published incomplete expression raw=%+v semantic=%+v", pair.name, query, pair.raw, pair.sem)
	}
	if len(pair.raw.Conditions) != 0 || len(pair.sem.Conditions) != 0 {
		t.Errorf("%s %s retained a condition for rejected ALL: raw=%+v semantic=%+v", pair.name, query, pair.raw.Conditions, pair.sem.Conditions)
	}
	if len(pair.raw.SyntaxDiagnostics) != 0 || len(pair.sem.SyntaxDiagnostics) != 0 {
		t.Errorf("%s %s invented native callbacks: raw=%+v semantic=%+v", pair.name, query, pair.raw.SyntaxDiagnostics, pair.sem.SyntaxDiagnostics)
	}
}

func requireAcceptedTwoKeyAll(t *testing.T, pair allKeyCardinalityPublicPair, tc allKeyCardinalityFactCase) {
	t.Helper()
	for _, result := range []any{pair.raw, pair.sem} {
		requireAllKeyCardinalityFact(t, result, false)
	}
	if len(pair.raw.Errors) != 0 || len(pair.sem.Errors) != 0 || pair.raw.ExpressionIncomplete || pair.sem.ExpressionIncomplete {
		t.Errorf("%s %s rejected two-key control: raw=%+v semantic=%+v", pair.name, tc.twoKey, pair.raw, pair.sem)
		return
	}
	for _, conditions := range [][]Condition{pair.raw.Conditions, pair.sem.Conditions} {
		if len(conditions) != 2 || conditions[0].Field != "a" || conditions[1].Field != "b" {
			t.Errorf("%s %s fields/arity=%+v, want a,b", pair.name, tc.twoKey, conditions)
			continue
		}
		for _, condition := range conditions {
			if condition.Operator != tc.operator {
				t.Errorf("%s %s operator=%q, want %q", pair.name, tc.twoKey, condition.Operator, tc.operator)
			}
			if tc.value != "" && (condition.RHS == nil || condition.RHS.Value != tc.value) {
				t.Errorf("%s %s rhs=%+v, want value %q", pair.name, tc.twoKey, condition.RHS, tc.value)
			}
			if tc.wrapper != "" && (condition.RHS == nil || condition.RHS.Wrapper != tc.wrapper) {
				t.Errorf("%s %s wrapper rhs=%+v, want %q", pair.name, tc.twoKey, condition.RHS, tc.wrapper)
			}
			if tc.ip && (condition.RHS == nil || condition.RHS.Kind != OperandCIDR) {
				t.Errorf("%s %s IP rhs=%+v, want CIDR operand", pair.name, tc.twoKey, condition.RHS)
			}
			if tc.list && (condition.RHS == nil || condition.RHS.Kind != OperandList || len(condition.RHS.Items) != 2) {
				t.Errorf("%s %s list rhs=%+v, want two authored items", pair.name, tc.twoKey, condition.RHS)
			}
		}
	}
	if pair.raw.Expression == nil || pair.raw.Expression.Operator != BooleanAnd || len(pair.raw.Expression.Children) != 2 {
		t.Errorf("%s %s raw expression=%+v, want two-child AND", pair.name, tc.twoKey, pair.raw.Expression)
	}
	if pair.sem.Expression == nil || pair.sem.Expression.Operator != BooleanAnd || len(pair.sem.Expression.Children) != 2 {
		t.Errorf("%s %s semantic expression=%+v, want two-child AND", pair.name, tc.twoKey, pair.sem.Expression)
	}
	if len(pair.raw.SyntaxDiagnostics) != 0 || len(pair.sem.SyntaxDiagnostics) != 0 {
		t.Errorf("%s %s valid control emitted callbacks: raw=%+v semantic=%+v", pair.name, tc.twoKey, pair.raw.SyntaxDiagnostics, pair.sem.SyntaxDiagnostics)
	}
}

func TestAllKeyCardinalityPositiveFactAcrossVisitorFamilies(t *testing.T) {
	for _, tc := range allKeyCardinalityFactCases() {
		t.Run(tc.name, func(t *testing.T) {
			for _, pair := range allKeyCardinalityPublicResults(tc.singleton) {
				requireRejectedAllKeyCardinality(t, pair, tc.singleton)
			}
			for _, pair := range allKeyCardinalityPublicResults(tc.twoKey) {
				requireAcceptedTwoKeyAll(t, pair, tc)
			}
		})
	}
}

func TestAllKeyCardinalityUsesTypedQuotedFieldNodes(t *testing.T) {
	for _, pair := range allKeyCardinalityPublicResults(`where(ALL("a,b")="x")`) {
		requireRejectedAllKeyCardinality(t, pair, `where(ALL("a,b")="x")`)
	}
	query := `where(ALL("a,b",c)="x")`
	for _, pair := range allKeyCardinalityPublicResults(query) {
		for _, result := range []any{pair.raw, pair.sem} {
			requireAllKeyCardinalityFact(t, result, false)
		}
		if len(pair.raw.Errors) != 0 || len(pair.raw.Conditions) != 2 || pair.raw.Conditions[0].Field != "a,b" || pair.raw.Conditions[1].Field != "c" {
			t.Errorf("%s %s raw quoted fields=%+v errors=%v", pair.name, query, pair.raw.Conditions, pair.raw.Errors)
		}
		if len(pair.sem.Errors) != 0 || len(pair.sem.Conditions) != 2 || pair.sem.Conditions[0].Field != "a,b" || pair.sem.Conditions[1].Field != "c" {
			t.Errorf("%s %s semantic quoted fields=%+v errors=%v", pair.name, query, pair.sem.Conditions, pair.sem.Errors)
		}
	}
}

func TestAllKeyCardinalityWithholdsOnlyRejectedLeaf(t *testing.T) {
	query := `where(ALL(a)="x" AND good="y")`
	for _, pair := range allKeyCardinalityPublicResults(query) {
		requireAllKeyCardinalityFact(t, pair.raw, true)
		requireAllKeyCardinalityFact(t, pair.sem, true)
		if !reflect.DeepEqual(pair.raw.Errors, []string{"ALL requires at least two keys"}) || !reflect.DeepEqual(pair.sem.Errors, pair.raw.Errors) {
			t.Errorf("%s sibling errors raw=%q semantic=%q", pair.name, pair.raw.Errors, pair.sem.Errors)
		}
		if len(pair.raw.Conditions) != 1 || pair.raw.Conditions[0].Field != "good" || len(pair.sem.Conditions) != 1 || pair.sem.Conditions[0].Field != "good" {
			t.Errorf("%s lost sibling or retained rejected leaf: raw=%+v semantic=%+v", pair.name, pair.raw.Conditions, pair.sem.Conditions)
		}
		if pair.raw.Expression != nil || pair.sem.Expression != nil || !pair.raw.ExpressionIncomplete || !pair.sem.ExpressionIncomplete {
			t.Errorf("%s sibling expression was not withheld: raw=%+v semantic=%+v", pair.name, pair.raw.Expression, pair.sem.Expression)
		}
	}
}

func TestAllKeyCardinalityIsClauseLocalForFromSelection(t *testing.T) {
	invalidFrom := `from(ALL(a)="x" AND source=foo) where(status=200)`
	for _, pair := range allKeyCardinalityPublicResults(invalidFrom) {
		requireAllKeyCardinalityFact(t, pair.raw, true)
		requireAllKeyCardinalityFact(t, pair.sem, true)
		if pair.raw.From == nil || pair.raw.From.Expression != nil || pair.sem.From == nil || pair.sem.From.Expression != nil {
			t.Errorf("%s invalid FROM expression escaped: raw=%+v semantic=%+v", pair.name, pair.raw.From, pair.sem.From)
		}
		if pair.raw.From != nil && (len(pair.raw.From.Conditions) != 1 || pair.raw.From.Conditions[0].Field != "source") {
			t.Errorf("%s invalid FROM lost/retained wrong sibling conditions: %+v", pair.name, pair.raw.From.Conditions)
		}
	}

	validFrom := `from(source=foo) where(ALL(a)="x" AND status=200)`
	for _, pair := range allKeyCardinalityPublicResults(validFrom) {
		requireAllKeyCardinalityFact(t, pair.raw, true)
		requireAllKeyCardinalityFact(t, pair.sem, true)
		if pair.raw.From == nil || pair.raw.From.Expression == nil || pair.sem.From == nil || pair.sem.From.Expression == nil {
			t.Errorf("%s later WHERE rejection erased valid FROM expression: raw=%+v semantic=%+v", pair.name, pair.raw.From, pair.sem.From)
		}
		if pair.raw.Expression != nil || pair.sem.Expression != nil || !pair.raw.ExpressionIncomplete || !pair.sem.ExpressionIncomplete {
			t.Errorf("%s global expression not withheld after WHERE rejection", pair.name)
		}
	}
}

func TestAllKeyCardinalityRecoveryDoesNotAssertPositiveFact(t *testing.T) {
	for _, query := range []string{
		`where(ALL()="x")`,
		`where(ALL(a,)="x")`,
		`where(ALL(a`,
		`where(ALL(a)=)`,
	} {
		for _, pair := range allKeyCardinalityPublicResults(query) {
			for _, result := range []any{pair.raw, pair.sem} {
				requireAllKeyCardinalityFact(t, result, false)
			}
			if len(pair.raw.Errors) == 0 || len(pair.sem.Errors) == 0 || len(pair.raw.SyntaxDiagnostics) == 0 || len(pair.sem.SyntaxDiagnostics) == 0 {
				t.Errorf("%s %s did not retain real parser failure callbacks: raw=%+v semantic=%+v", pair.name, query, pair.raw, pair.sem)
			}
			for _, errs := range [][]string{pair.raw.Errors, pair.sem.Errors} {
				for _, message := range errs {
					if message == "ALL requires at least two keys" {
						t.Errorf("%s %s emitted semantic arity error for a recovered condition: %q", pair.name, query, message)
					}
				}
			}
		}
	}
}

func TestAllKeyCardinalityAtomicFailuresDoNotPublishFact(t *testing.T) {
	query := `where(ALL(a)="x")`
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, result := range map[string]any{
		"canceled extraction": ExtractConditionsContext(ctx, query),
		"canceled analysis":   AnalyzeQueryContext(ctx, query),
	} {
		requireAllKeyCardinalityFact(t, result, false)
		data, _ := json.Marshal(result)
		v := reflect.ValueOf(result).Elem()
		if v.FieldByName("Errors").Len() == 0 || v.FieldByName("Conditions").Len() != 0 || !v.FieldByName("Expression").IsNil() {
			t.Errorf("%s did not return atomic failure: %s", name, data)
		}
	}
	limits := defaultParseLimits()
	limits.maxWork = 1
	for name, result := range map[string]any{
		"resource-limited extraction": extractConditionsContext(context.Background(), query, limits),
		"resource-limited analysis":   analyzeQueryContext(context.Background(), query, limits),
	} {
		requireAllKeyCardinalityFact(t, result, false)
		data, _ := json.Marshal(result)
		v := reflect.ValueOf(result).Elem()
		conditions := v.FieldByName("Conditions")
		if v.FieldByName("Errors").Len() == 0 || !conditions.IsValid() || conditions.Len() != 0 || !v.FieldByName("Expression").IsNil() {
			t.Errorf("%s returned partial failure result: %s", name, data)
		}
	}
}
