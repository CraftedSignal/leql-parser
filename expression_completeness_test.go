package leql

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
)

func TestDamagedSourceClauseExpressionCompleteness(t *testing.T) {
	for _, tc := range []struct {
		query  string
		fields []string
	}{
		{`where(status@ =200) sort(desc)`, []string{"status"}},
		{`where(a=+1foo OR b=2) sort(desc)`, []string{"a", "", "b"}},
		{`where(status=200) trailing sort(desc)`, []string{"status"}},
		{`where(status=200) @ sort(desc)`, []string{"status"}},
		{`from(source=foo) where(status=200) @ sort(desc)`, []string{"source", "status"}},
		{`where() sort(desc)`, []string{}},
		{`where((status=200 OR )) sort(desc)`, []string{"status"}},
		{`where(status=200 OR ) sort(desc)`, []string{"status"}},
		{`where(status=200 sort(desc)`, []string{"status"}},
		{`from(source@ =foo) where(status=200) sort(desc)`, []string{"source", "status"}},
		{`from(source=foo) where(status@ =200) sort(desc)`, []string{"source", "status"}},
		{`from(source=foo) where(status=200 OR ) sort(desc)`, []string{"source", "status"}},
		{`from(source=foo OR ) where(status=200) sort(desc)`, []string{"source", "status"}},
	} {
		for name, result := range clausePublicResults(tc.query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Conditions []Condition         `json:"conditions"`
				Expression json.RawMessage     `json:"expression"`
				Incomplete bool                `json:"expression_incomplete"`
				Errors     []string            `json:"errors"`
				Sort       []SortSpecification `json:"sort"`
				Commands   []string            `json:"commands"`
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			fields := make([]string, len(wire.Conditions))
			for i, c := range wire.Conditions {
				fields[i] = c.Field
			}
			if !wire.Incomplete || len(wire.Expression) != 0 || len(wire.Errors) == 0 || !reflect.DeepEqual(fields, tc.fields) || !reflect.DeepEqual(wire.Sort, []SortSpecification{{Direction: "desc"}}) || (!strings.Contains(strings.Join(wire.Commands, " "), "where") && !strings.Contains(strings.Join(wire.Commands, " "), "from")) {
				t.Errorf("%s %s: damaged source model = %s", name, tc.query, data)
			}
		}
	}
}

func TestSourceCompletenessIsStructuralAndClauseLocal(t *testing.T) {
	for _, query := range []string{
		`from(source=foo) where(status=200 OR action=deny) sort(desc@ )`,
		`where(status=200) groupby(user@ )`,
		`where(status=200) groupby(user,)`,
		`where(status=200) sort(desc`,
		`where(status=200) groupby(user calculate(count)`,
		`where(a==/x/i AND ok=1)`, // A semantic key-type error retains its best-effort tree.
		`where("中😀@"=200 OR text="@") sort(desc)`,
		`where(text =~ /@/) sort(desc)`,
		`where(a=+1 OR b=2) sort(desc)`,
		`where(a=+1.5 OR b=2) sort(desc)`,
		`from(source=foo) where(status=200, loose) sort(desc)`,
	} {
		for name, result := range clausePublicResults(query) {
			data, _ := json.Marshal(result)
			var wire map[string]json.RawMessage
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			if wire["expression_incomplete"] != nil || wire["expression"] == nil {
				t.Errorf("%s %s: intact source expression lost: %s", name, query, data)
			}
		}
	}
}

func TestIncompleteExpressionJSONCannotTriggerSemanticFallback(t *testing.T) {
	var result ParseResult
	if err := json.Unmarshal([]byte(`{"expression_incomplete":true,"conditions":[{"field":"a","operator":"=","value":"1"}]}`), &result); err != nil {
		t.Fatal(err)
	}
	semantic := semanticFromExtraction(&result, nil)
	if semantic.Expression != nil {
		t.Fatalf("reconstructed incomplete expression: %+v", semantic.Expression)
	}
	data, _ := json.Marshal(semantic)
	if !strings.Contains(string(data), `"expression_incomplete":true`) {
		t.Fatalf("semantic flag missing: %s", data)
	}
	// Older/manual results retain the documented flat-condition fallback.
	legacy := semanticFromExtraction(&ParseResult{Conditions: result.Conditions}, nil)
	if legacy.Expression == nil {
		t.Fatal("legacy condition fallback lost")
	}
	semantic.Conditions[0].Field = "changed"
	if result.Conditions[0].Field != "a" {
		t.Fatal("semantic conditions alias extraction")
	}
}

func TestSourceCompletenessCanceledAndBudgeted(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	query := `from(source=foo) where(status=200 OR ) sort(desc)`
	for name, result := range map[string]any{"extract": ExtractConditionsContext(ctx, query), "analyze": AnalyzeQueryContext(ctx, query), "extract-options": ExtractConditionsContextWithOptions(ctx, query, Options{}), "analyze-options": AnalyzeQueryContextWithOptions(ctx, query, Options{})} {
		assertSourceCompletenessFailure(t, name, result)
	}
	limits := defaultParseLimits()
	limits.maxWork = 1
	assertSourceCompletenessFailure(t, "extract-budget", extractConditionsContext(context.Background(), query, limits))
	assertSourceCompletenessFailure(t, "analyze-budget", analyzeQueryContext(context.Background(), query, limits))
	// Calls do not retain damage or incompleteness from preceding malformed input.
	for i := 0; i < 3; i++ {
		_ = ExtractConditions(query)
		r := ExtractConditions(`where(status=200) sort(desc)`)
		data, _ := json.Marshal(r)
		if len(r.Errors) != 0 || r.Expression == nil || strings.Contains(string(data), "expression_incomplete") {
			t.Fatalf("valid call contaminated: %s", data)
		}
	}
}

func assertSourceCompletenessFailure(t *testing.T, name string, result any) {
	t.Helper()
	data, _ := json.Marshal(result)
	var wire struct {
		Conditions []Condition
		Expression json.RawMessage
		Errors     []string
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire.Errors) == 0 || len(wire.Conditions) != 0 || len(wire.Expression) != 0 {
		t.Errorf("%s returned partial failed parse: %s", name, data)
	}
}

// Parser recovery can have no ErrorNode. Tracking its owning source context
// must obey the same cooperative budget as parsing and conversion.
func TestSourceDiagnosticOwnershipUsesBudget(t *testing.T) {
	parser := NewLEQLParser(antlr.NewCommonTokenStream(NewLEQLLexer(antlr.NewInputStream(`where(a=1)`)), antlr.TokenDefaultChannel))
	tree := parser.Query()
	parser.SetParserRuleContext(tree.WhereClause().(antlr.ParserRuleContext))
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
			listener := &errorListener{budget: budget}
			defer func() {
				value := recover()
				if _, ok := value.(budgetAbort); !ok {
					t.Fatalf("expected bounded diagnostic abort, got %v", value)
				}
				if len(listener.errors) != 0 || len(listener.sourceSyntaxDamage) != 0 {
					t.Fatal("retained partial diagnostic ownership")
				}
			}()
			listener.SyntaxError(parser, nil, 1, 1, "fixture source recovery", nil)
		})
	}
}

func TestUnattributedSyntaxDamageWithholdsFilter(t *testing.T) {
	for _, query := range []string{
		`where(status=200) trailing`,
		`where(status=200) @`,
		`from(source=foo) @ where(status=200)`,
		`where(status=200) sort(desc) trailing`,
		`where(status=200) sort(desc) @`,
	} {
		for name, result := range clausePublicResults(query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Expression json.RawMessage
				Incomplete bool `json:"expression_incomplete"`
				Errors     []string
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			if !wire.Incomplete || len(wire.Expression) != 0 || len(wire.Errors) == 0 {
				t.Errorf("%s %s: ambiguous damage published filter: %s", name, query, data)
			}
		}
	}
}
