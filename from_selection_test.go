package leql

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestFromSelectionIsSeparateAndCombinedViewRemainsCompatible(t *testing.T) {
	official := ExtractConditions(`from(event_type=process_start_event) where(process.cmd_line ICONTAINS "malware.exe")`)
	if len(official.Errors) != 0 || official.From == nil || len(official.From.Conditions) != 1 || official.From.Conditions[0].Field != "event_type" {
		t.Fatalf("official detection-rule FROM selector was not isolated: %+v", official)
	}
	if len(official.Conditions) != 2 || official.Conditions[1].Field != "process.cmd_line" {
		t.Fatalf("legacy combined conditions changed for official example: %+v", official.Conditions)
	}

	query := `from(event_type=process_start_event AND (source=linux OR source=windows)) where(process.cmd_line ICONTAINS "malware.exe")`
	got := ExtractConditions(query)
	if len(got.Errors) != 0 {
		t.Fatalf("ExtractConditions errors: %v", got.Errors)
	}
	if got.From == nil || len(got.From.Conditions) != 3 || got.From.Expression == nil {
		t.Fatalf("missing separate FROM metadata: %+v", got.From)
	}
	if got.From.Conditions[0].Field != "event_type" || got.From.Conditions[1].Field != "source" || got.From.Conditions[2].Field != "source" {
		t.Fatalf("unexpected FROM conditions: %+v", got.From.Conditions)
	}
	if got.From.Expression.Operator != BooleanAnd || len(got.From.Expression.Children) != 2 || got.From.Expression.Children[1].Operator != BooleanOr {
		t.Fatalf("FROM boolean structure not preserved: %+v", got.From.Expression)
	}
	if got.From.Expression.Children[0].ConditionIndex != 0 || got.From.Expression.Children[1].Children[0].ConditionIndex != 1 || got.From.Expression.Children[1].Children[1].ConditionIndex != 2 {
		t.Fatalf("FROM expression indexes are not local: %+v", got.From.Expression)
	}
	if len(got.Conditions) != 4 || got.Conditions[0].Field != "event_type" || got.Conditions[3].Field != "process.cmd_line" {
		t.Fatalf("legacy combined conditions changed: %+v", got.Conditions)
	}
	if got.Expression == nil || got.Expression.Operator != BooleanAnd || len(got.Expression.Children) != 3 || got.Expression.Children[1].Operator != BooleanOr {
		t.Fatalf("legacy combined expression changed: %+v", got.Expression)
	}

	semantic := AnalyzeQuery(query)
	if semantic.From == nil || len(semantic.From.Conditions) != 3 || semantic.From.Expression == nil || semantic.From.Expression.Operator != BooleanAnd {
		t.Fatalf("semantic FROM metadata missing: %+v", semantic.From)
	}
	if semantic.From.Expression.Children[0].Condition.Field != "event_type" || semantic.From.Expression.Children[1].Children[1].Condition.Field != "source" {
		t.Fatalf("semantic FROM expression points outside its local conditions: %+v", semantic.From.Expression)
	}
	if semantic.Expression == nil || semantic.Expression.Operator != BooleanAnd || len(semantic.Expression.Children) != 3 || semantic.Expression.Children[1].Operator != BooleanOr {
		t.Fatalf("semantic combined expression changed: %+v", semantic.Expression)
	}

	for name, value := range map[string]any{"extract": got, "semantic": semantic} {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal %s: %v", name, err)
		}
		var wire map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &wire); err != nil {
			t.Fatalf("unmarshal %s: %v", name, err)
		}
		if _, ok := wire["from"]; !ok {
			t.Errorf("%s JSON omitted from selection: %s", name, encoded)
		}
		switch name {
		case "extract":
			var decoded ParseResult
			if err := json.Unmarshal(encoded, &decoded); err != nil {
				t.Fatalf("round-trip extract: %v", err)
			}
			if !reflect.DeepEqual(decoded.From, got.From) {
				t.Errorf("extract JSON round-trip changed source metadata: got=%+v want=%+v", decoded.From, got.From)
			}
		case "semantic":
			var decoded SemanticQuery
			if err := json.Unmarshal(encoded, &decoded); err != nil {
				t.Fatalf("round-trip semantic: %v", err)
			}
			if !reflect.DeepEqual(decoded.From, semantic.From) {
				t.Errorf("semantic JSON round-trip changed source metadata: got=%+v want=%+v", decoded.From, semantic.From)
			}
		}
	}
}

func TestFromSelectionLogicalOpsMatchNegatedCombinedExpression(t *testing.T) {
	for _, query := range []string{
		`from(NOT (event_type=A OR event_type=B)) where(a=1)`,
		`from(NOT ((event_type=A OR event_type=B) AND source=C)) where(a=1)`,
		`from(event_type=A OR NOT (event_type=B OR source=C)) where(a=1)`,
	} {
		got := ExtractConditions(query)
		if len(got.Errors) != 0 || got.From == nil {
			t.Fatalf("query %q failed extraction: %+v", query, got)
		}
		if len(got.From.Conditions) > len(got.Conditions) {
			t.Fatalf("query %q has inconsistent source/combined lengths: %+v", query, got)
		}
		for i, sourceCondition := range got.From.Conditions {
			if sourceCondition.LogicalOp != got.Conditions[i].LogicalOp {
				t.Errorf("query %q condition %d has source LogicalOp %q, combined LogicalOp %q", query, i, sourceCondition.LogicalOp, got.Conditions[i].LogicalOp)
			}
		}
	}
}

func TestFromSelectionIsAbsentWithoutFromAndWithDamagedFrom(t *testing.T) {
	if got := ExtractConditions(`where(status=200)`); got.From != nil {
		t.Fatalf("invented FROM selection: %+v", got.From)
	}
	for _, query := range []string{
		`from(event_type=process_start_event OR ) where(status=200)`,
		`from(event_type=process_start_event where(status=200)`,
	} {
		got := ExtractConditions(query)
		if len(got.Errors) == 0 || !got.ExpressionIncomplete {
			t.Fatalf("expected incomplete source expression for %q: %+v", query, got)
		}
		if got.From != nil {
			t.Errorf("published partial FROM selection for %q: %+v", query, got.From)
		}
	}
}

func TestFromSelectionSurvivesDamagedWhereAndOptions(t *testing.T) {
	query := `from(event_type=process_start_event) where(status=200 OR )`
	got := ExtractConditionsWithOptions(query, Options{KnownFields: []string{"status"}})
	if got.From == nil || len(got.From.Conditions) != 1 || got.From.Conditions[0].Field != "event_type" {
		t.Fatalf("damaged WHERE erased intact FROM selection: %+v", got.From)
	}
	if !got.ExpressionIncomplete || got.Expression != nil {
		t.Fatalf("expected combined expression to be withheld: %+v", got)
	}
	semantic := AnalyzeQueryWithOptions(query, Options{KnownFields: []string{"status"}})
	if semantic.From == nil || len(semantic.From.Conditions) != 1 || semantic.Expression != nil {
		t.Fatalf("semantic source scope mismatch: %+v", semantic)
	}
}

func TestFromSelectionCancellationAndOutputBudget(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	query := `from(event_type=process_start_event) where(status=200)`
	if got := ExtractConditionsContext(ctx, query); got.From != nil || len(got.Errors) == 0 {
		t.Fatalf("canceled extraction published source metadata: %+v", got)
	}
	if got := AnalyzeQueryContext(ctx, query); got.From != nil || len(got.Errors) == 0 {
		t.Fatalf("canceled analysis published source metadata: %+v", got)
	}

	limits := defaultParseLimits()
	limits.maxOutputItems = 3
	got := extractConditionsContext(context.Background(), query, limits)
	if got.From != nil || len(got.Errors) == 0 {
		t.Fatalf("output budget failure published partial source metadata: %+v", got)
	}
	semantic := analyzeQueryContextWithOptions(context.Background(), query, limits, Options{})
	if semantic.From != nil || len(semantic.Errors) == 0 {
		t.Fatalf("semantic output budget failure published partial source metadata: %+v", semantic)
	}
}

func TestFromSelectionConditionsAreIndependentCopies(t *testing.T) {
	got := ExtractConditions(`from(status IN [200, 201]) where(action=allow)`)
	if len(got.Errors) != 0 || got.From == nil || len(got.From.Conditions) != 1 || len(got.Conditions) != 2 {
		t.Fatalf("unexpected parse: %+v", got)
	}
	if got.From.Conditions[0].RHS == nil || got.Conditions[0].RHS == nil {
		t.Fatalf("missing typed RHS: %+v", got)
	}
	if got.From.Conditions[0].RHS == got.Conditions[0].RHS || !reflect.DeepEqual(got.From.Conditions[0].RHS, got.Conditions[0].RHS) {
		t.Fatalf("FROM and combined conditions should carry equal independent RHS values: from=%p combined=%p", got.From.Conditions[0].RHS, got.Conditions[0].RHS)
	}
	got.From.Conditions[0].RHS.Items[0].Value = "mutated"
	got.From.Conditions[0].Alternatives = []string{"mutated"}
	if got.Conditions[0].RHS.Items[0].Value != "200" || got.Conditions[0].Alternatives[0] != "200" {
		t.Fatalf("mutating source metadata affected legacy conditions: %+v", got.Conditions[0])
	}
}
