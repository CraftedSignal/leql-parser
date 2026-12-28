package leql

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type expectedSyntaxDiagnostic struct {
	Kind    string `json:"kind"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

type syntaxDiagnosticExpectation struct {
	Name                 string                     `json:"name"`
	Query                string                     `json:"query"`
	LegacyErrors         []string                   `json:"legacy_errors"`
	ExpressionIncomplete bool                       `json:"expression_incomplete"`
	Diagnostics          []expectedSyntaxDiagnostic `json:"diagnostics"`
}

type syntaxDiagnosticExpectationFile struct {
	Cases []syntaxDiagnosticExpectation `json:"cases"`
}

func TestNativeSyntaxDiagnosticsContract(t *testing.T) {
	data, err := os.ReadFile("testdata/native_syntax_diagnostics_expectations.json")
	if err != nil {
		t.Fatal(err)
	}
	var expectations syntaxDiagnosticExpectationFile
	if err := json.Unmarshal(data, &expectations); err != nil {
		t.Fatal(err)
	}

	type resultPair struct {
		raw      *ParseResult
		semantic *SemanticQuery
	}
	results := make(map[string]resultPair, len(expectations.Cases))
	for _, tc := range expectations.Cases {
		results[tc.Name] = resultPair{ExtractConditions(tc.Query), AnalyzeQuery(tc.Query)}
	}
	valid := "two-key ALL is accepted by grammar"
	lexical := "discarded invalid character inside WHERE"

	// Check every legacy result and source role before reading the new field.
	legacyFailed := false
	for _, tc := range expectations.Cases {
		pair := results[tc.Name]
		if !reflect.DeepEqual(pair.raw.Errors, tc.LegacyErrors) {
			t.Errorf("%s raw legacy Errors = %#v, want %#v", tc.Name, pair.raw.Errors, tc.LegacyErrors)
			legacyFailed = true
		}
		if !reflect.DeepEqual(pair.semantic.Errors, tc.LegacyErrors) {
			t.Errorf("%s semantic legacy Errors = %#v, want %#v", tc.Name, pair.semantic.Errors, tc.LegacyErrors)
			legacyFailed = true
		}
		if pair.raw.ExpressionIncomplete != tc.ExpressionIncomplete || pair.semantic.ExpressionIncomplete != tc.ExpressionIncomplete {
			t.Errorf("%s legacy completeness raw=%v semantic=%v, want %v", tc.Name, pair.raw.ExpressionIncomplete, pair.semantic.ExpressionIncomplete, tc.ExpressionIncomplete)
			legacyFailed = true
		}
		if tc.ExpressionIncomplete && pair.raw.Expression != nil {
			t.Errorf("%s legacy incomplete result published Expression %#v", tc.Name, pair.raw.Expression)
			legacyFailed = true
		}
	}
	validRaw := results[valid].raw
	if validRaw.Expression == nil || validRaw.Expression.Operator != BooleanAnd || len(validRaw.Expression.Children) != 2 {
		t.Errorf("valid two-key ALL legacy expression = %#v, want two-child AND", validRaw.Expression)
		legacyFailed = true
	}
	if legacyFailed {
		return
	}

	// Non-syntax API failures must not receive invented native callbacks.
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	canceledRaw := ExtractConditionsContext(canceled, `where(a="x")`)
	canceledSemantic := AnalyzeQueryContext(canceled, `where(a="x")`)
	optionRaw := ExtractConditionsWithOptions(`where(a="x")`, Options{KnownFields: []string{"sta\xfftus"}})
	optionSemantic := AnalyzeQueryWithOptions(`where(a="x")`, Options{KnownFields: []string{"sta\xfftus"}})
	if len(canceledRaw.Errors) == 0 || len(canceledSemantic.Errors) == 0 || len(optionRaw.Errors) == 0 || len(optionSemantic.Errors) == 0 {
		t.Fatalf("non-syntax rejection controls unexpectedly succeeded: canceled raw=%+v semantic=%+v; option raw=%+v semantic=%+v", canceledRaw, canceledSemantic, optionRaw, optionSemantic)
	}

	assertDiagnostics := func(name string, value any, want []expectedSyntaxDiagnostic) {
		t.Helper()
		field := reflect.ValueOf(value).Elem().FieldByName("SyntaxDiagnostics")
		if !field.IsValid() {
			t.Errorf("%s: public SyntaxDiagnostics field is absent", name)
			return
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Errorf("%s: marshal: %v", name, err)
			return
		}
		var wire map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &wire); err != nil {
			t.Errorf("%s: decode JSON: %v", name, err)
			return
		}
		if len(want) == 0 {
			if field.Len() != 0 || wire["syntax_diagnostics"] != nil {
				t.Errorf("%s: expected omitted empty diagnostics, got field=%v JSON=%s", name, field.Interface(), encoded)
			}
			return
		}
		if field.Len() != len(want) {
			t.Errorf("%s: got %d diagnostics, want %d: %s", name, field.Len(), len(want), encoded)
			return
		}
		gotWire := make([]expectedSyntaxDiagnostic, 0, field.Len())
		for i := 0; i < field.Len(); i++ {
			diagnostic := field.Index(i)
			got := expectedSyntaxDiagnostic{
				Kind:    diagnostic.FieldByName("Kind").String(),
				Line:    int(diagnostic.FieldByName("Line").Int()),
				Column:  int(diagnostic.FieldByName("Column").Int()),
				Message: diagnostic.FieldByName("Message").String(),
			}
			gotWire = append(gotWire, got)
		}
		if !reflect.DeepEqual(gotWire, want) {
			t.Errorf("%s diagnostics = %#v, want %#v", name, gotWire, want)
		}
		wireDiagnostics, ok := wire["syntax_diagnostics"]
		if !ok {
			t.Errorf("%s: nonempty diagnostics omitted from JSON: %s", name, encoded)
			return
		}
		var decoded []expectedSyntaxDiagnostic
		if err := json.Unmarshal(wireDiagnostics, &decoded); err != nil || !reflect.DeepEqual(decoded, want) {
			t.Errorf("%s JSON diagnostics = %s (%v), want %#v", name, wireDiagnostics, err, want)
		}
	}

	for _, tc := range expectations.Cases {
		pair := results[tc.Name]
		assertDiagnostics(tc.Name+" raw", pair.raw, tc.Diagnostics)
		assertDiagnostics(tc.Name+" semantic", pair.semantic, tc.Diagnostics)
	}
	assertDiagnostics("canceled raw", canceledRaw, nil)
	assertDiagnostics("canceled semantic", canceledSemantic, nil)
	assertDiagnostics("invalid option raw", optionRaw, nil)
	assertDiagnostics("invalid option semantic", optionSemantic, nil)

	// Semantic conversion must own a deep copy of extraction's records.
	budget, cancelBudget := newParseBudget(context.Background(), defaultParseLimits())
	defer cancelBudget()
	lexicalRaw := results[lexical].raw
	owned := semanticFromExtraction(lexicalRaw, budget)
	rawField := reflect.ValueOf(lexicalRaw).Elem().FieldByName("SyntaxDiagnostics")
	semanticField := reflect.ValueOf(owned).Elem().FieldByName("SyntaxDiagnostics")
	if rawField.IsValid() && semanticField.IsValid() && rawField.Len() == 1 && semanticField.Len() == 1 && rawField.Index(0).Addr().Pointer() == semanticField.Index(0).Addr().Pointer() {
		t.Errorf("semantic conversion aliases raw diagnostic slice storage")
	}
	if rawField.IsValid() && semanticField.IsValid() && rawField.Len() == 1 && semanticField.Len() == 1 {
		rawField.Index(0).FieldByName("Message").SetString("caller mutation")
		if got := semanticField.Index(0).FieldByName("Message").String(); got != "token recognition error at: '@ '" {
			t.Errorf("semantic diagnostic changed after raw result mutation: %q", got)
		}
	}
}
