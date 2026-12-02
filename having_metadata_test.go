package leql

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// HAVING filters groups after aggregation, rather than filtering input events:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
func TestHavingPredicateSurvivesPublicProjections(t *testing.T) {
	for _, tc := range []struct{ query, function, field, operator, kind, value string }{
		{`where(status=200) groupby(user) having(count>15)`, "count", "", ">", "number", "15"},
		{`where(status=200) groupby(user) calculate(unique:country) having(unique:country>1)`, "distinct_count", "country", ">", "number", "1"},
		{`where(status=200) groupby(user) calculate(sd:duration) having(sd:duration>=1.2300)`, "stddev", "duration", ">=", "number", "1.2300"},
		{`where(status=200) groupby(user) calculate(bytes) having(bytes!=0)`, "bytes", "", "!=", "number", "0"},
		{`where(status=200) groupby(user) calculate(sum:"event.size") having(sum:"event.size"<1e20)`, "sum", "event.size", "<", "number", "1e20"},
		{`where(status=200) groupby(user) calculate(average:duration) having(average:duration="10")`, "avg", "duration", "=", "string", "10"},
		{`where(status=200) groupby(user) calculate(percentile(95):duration) having(percentile(95):duration>10)`, "percentile(95)", "duration", ">", "number", "10"},
		{`where(status=200) groupby(user) calculate(percentile(99):duration) having(pctl(99):duration>10)`, "percentile(99)", "duration", ">", "number", "10"},
		{`where(status=200) groupby(user) calculate(percentile(95):"") having(percentile(95):"">10)`, "percentile(95)", "", ">", "number", "10"},
	} {
		ctx := context.Background()
		for name, result := range map[string]any{
			"extract": ExtractConditions(tc.query), "extract-context": ExtractConditionsContext(ctx, tc.query),
			"extract-options": ExtractConditionsWithOptions(tc.query, Options{}), "extract-context-options": ExtractConditionsContextWithOptions(ctx, tc.query, Options{}),
			"semantic": AnalyzeQuery(tc.query), "semantic-context": AnalyzeQueryContext(ctx, tc.query),
			"semantic-options": AnalyzeQueryWithOptions(tc.query, Options{}), "semantic-context-options": AnalyzeQueryContextWithOptions(ctx, tc.query, Options{}),
		} {
			encoded, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Errors     []string `json:"errors"`
				Conditions []struct {
					Field string `json:"field"`
				} `json:"conditions"`
				Having *struct {
					Function string `json:"function"`
					Field    string `json:"field"`
					Operator string `json:"operator"`
					RHS      *struct {
						Kind  string `json:"kind"`
						Value string `json:"value"`
					} `json:"rhs"`
				} `json:"having"`
			}
			if err := json.Unmarshal(encoded, &wire); err != nil {
				t.Fatal(err)
			}
			if len(wire.Errors) != 0 || len(wire.Conditions) != 1 || wire.Conditions[0].Field != "status" || wire.Having == nil || wire.Having.RHS == nil {
				t.Errorf("%s %s lost aggregate predicate or event filter: %s", name, tc.query, encoded)
				continue
			}
			h := wire.Having
			if h.Function != tc.function || h.Field != tc.field || h.Operator != tc.operator || h.RHS.Kind != tc.kind || h.RHS.Value != tc.value {
				t.Errorf("%s %s: %s", name, tc.query, encoded)
			}
		}
	}
}

func TestHavingCalculationRequiresCalculateClause(t *testing.T) {
	for _, query := range []string{`groupby(user) having(sum:duration>10)`, `where(status=200) groupby(user) having(unique:country>1)`, `groupby(user) having(percentile(95):duration>10)`, `groupby(user) having(percentile(95):"">10)`} {
		t.Run(query, func(t *testing.T) {
			parsed := ExtractConditions(query)
			if len(parsed.Errors) == 0 || parsed.Having != nil {
				t.Errorf("extraction accepted a calculated having without calculate(): %+v", parsed)
			}
			analyzed := AnalyzeQuery(query)
			if len(analyzed.Errors) == 0 || analyzed.Having != nil {
				t.Errorf("analysis accepted a calculated having without calculate(): %+v", analyzed)
			}
		})
	}
	for _, query := range []string{`groupby(user) having(percentile(95)>10)`, `groupby(user) having(pctl(95)>10)`, `groupby(user) having(percentile(95):>10)`} {
		t.Run(query, func(t *testing.T) {
			parsed, analyzed := ExtractConditions(query), AnalyzeQuery(query)
			if len(parsed.Errors) == 0 || parsed.Having != nil {
				t.Errorf("extraction accepted missing or malformed percentile key: %+v", parsed)
			}
			if len(analyzed.Errors) == 0 || analyzed.Having != nil {
				t.Errorf("analysis accepted missing or malformed percentile key: %+v", analyzed)
			}
		})
	}
	for _, query := range []string{
		`groupby(user) calculate(count) having(sum:duration>10)`,
		`groupby(user) calculate(sum:duration@ ) having(sum:duration>10)`,
		`groupby(user) having(sum:duration>10) calculate(sum:duration)`,
	} {
		t.Run(query, func(t *testing.T) {
			parsed, analyzed := ExtractConditions(query), AnalyzeQuery(query)
			if len(parsed.Errors) == 0 || parsed.Having != nil {
				t.Errorf("extraction accepted missing, malformed, or out-of-order calculate(): %+v", parsed)
			}
			if len(analyzed.Errors) == 0 || analyzed.Having != nil {
				t.Errorf("analysis accepted missing, malformed, or out-of-order calculate(): %+v", analyzed)
			}
		})
	}
	for _, query := range []string{
		`groupby(user) calculate(sum:duration) having(sum:duration>10)`,
		// The docs require a fielded calculate() clause but do not clearly state
		// that this parser should validate its function/key against HAVING.
		`groupby(user) calculate(max:duration) having(sum:duration>10)`,
		`groupby(user) calculate(sum:other) having(sum:duration>10)`,
	} {
		parsed, analyzed := ExtractConditions(query), AnalyzeQuery(query)
		if len(parsed.Errors) != 0 || parsed.Having == nil {
			t.Errorf("fielded calculate() order or best-effort mismatch metadata changed for %q: %+v", query, parsed)
		}
		if len(analyzed.Errors) != 0 || analyzed.Having == nil {
			t.Errorf("analysis changed fielded calculate() behavior for %q: %+v", query, analyzed)
		}
	}
}

func TestHavingOperandFlagsAndLimits(t *testing.T) {
	query := `where(status=200) groupby(user) having(count=/^error/i)`
	for _, got := range []*HavingPredicate{ExtractConditions(query).Having, AnalyzeQuery(query).Having} {
		if got == nil || got.RHS == nil || got.RHS.Kind != OperandRegex || got.RHS.Value != "^error" || got.RHS.RegexFlags != "i" {
			t.Fatalf("lost regex operand syntax: %+v", got)
		}
	}
	limits := defaultParseLimits()
	limits.maxOutputItems = 1
	for _, result := range []*ParseResult{extractConditionsContext(context.Background(), query, limits)} {
		if len(result.Errors) == 0 || !strings.Contains(result.Errors[0], "output") || result.Having != nil || len(result.Conditions) != 0 {
			t.Fatalf("partial extraction after budget rejection: %+v", result)
		}
	}
	semantic := analyzeQueryContext(context.Background(), query, limits)
	if len(semantic.Errors) == 0 || semantic.Having != nil || len(semantic.Conditions) != 0 {
		t.Fatalf("partial semantic output after budget rejection: %+v", semantic)
	}
}

func TestHavingCloneAndAbsence(t *testing.T) {
	without := ExtractConditions(`where(status=200)`)
	if without.Having != nil || AnalyzeQuery(`where(status=200)`).Having != nil {
		t.Fatal("missing having clause produced an aggregate predicate")
	}
	parsed := ExtractConditions(`where(status=200) groupby(user) having(count>15)`)
	semantic := semanticFromExtraction(parsed, nil)
	if parsed.Having == nil || semantic.Having == nil || parsed.Having.RHS == nil || semantic.Having.RHS == nil {
		t.Fatal("missing aggregate predicate")
	}
	semantic.Having.Function = "changed"
	semantic.Having.RHS.Value = "changed"
	if parsed.Having.Function != "count" || parsed.Having.RHS.Value != "15" {
		t.Fatal("semantic aggregate predicate aliases extraction")
	}
}

func TestMalformedHavingDoesNotInventPredicate(t *testing.T) {
	for _, query := range []string{
		`groupby(user) having(count>)`,
		`groupby(user) having(>15)`,
		`groupby(user) having(sum:>15)`,
		`groupby(user) having(sum:>15>16)`,
		`groupby(user) having(count)`,
	} {
		for _, r := range []*ParseResult{ExtractConditions(query), ExtractConditionsContext(context.Background(), query)} {
			if len(r.Errors) == 0 || r.Having != nil {
				t.Errorf("%q fabricated predicate: %+v", query, r)
			}
		}
		for _, r := range []*SemanticQuery{AnalyzeQuery(query), AnalyzeQueryContext(context.Background(), query)} {
			if len(r.Errors) == 0 || r.Having != nil {
				t.Errorf("%q fabricated semantic predicate: %+v", query, r)
			}
		}
	}
	valid := ExtractConditions(`groupby(user) having(count="")`)
	if len(valid.Errors) != 0 || valid.Having == nil || valid.Having.RHS == nil || valid.Having.RHS.Value != "" || valid.Having.RHS.Kind != OperandString {
		t.Fatalf("explicit empty operand lost: %+v", valid)
	}
}
