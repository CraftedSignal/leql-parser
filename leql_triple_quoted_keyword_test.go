package leql

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestTripleQuotedKeywordSearch(t *testing.T) {
	const value = "don’t stop “the thing” /y"
	// Rapid7 documents triple quoting for keyword searches containing mixed
	// quote characters: https://docs.rapid7.com/release-notes/insightidr/20210908/
	for _, query := range []string{
		`where("""don’t stop “the thing” /y""")`,
		`where('''don’t stop “the thing” /y''')`,
	} {
		t.Run(query, func(t *testing.T) {
			for api, result := range map[string]*ParseResult{
				"extract":         ExtractConditions(query),
				"context":         ExtractConditionsContext(context.Background(), query),
				"options":         ExtractConditionsWithOptions(query, Options{}),
				"context options": ExtractConditionsContextWithOptions(context.Background(), query, Options{}),
			} {
				if len(result.Errors) != 0 || len(result.Conditions) != 1 {
					t.Fatalf("%s: %+v", api, result)
				}
				condition := result.Conditions[0]
				if condition.Field != "" || condition.Operator != "keyword" || condition.Value != value {
					t.Fatalf("%s: %+v", api, condition)
				}
			}
			for api, semantic := range map[string]*SemanticQuery{
				"analyze":                 AnalyzeQuery(query),
				"analyze context":         AnalyzeQueryContext(context.Background(), query),
				"analyze options":         AnalyzeQueryWithOptions(query, Options{}),
				"analyze context options": AnalyzeQueryContextWithOptions(context.Background(), query, Options{}),
			} {
				if len(semantic.Errors) != 0 || len(semantic.Conditions) != 1 || semantic.Conditions[0].Value != value {
					t.Fatalf("%s: %+v", api, semantic)
				}
			}
			if literalParseShape(ExtractConditions(query).Expression) != "0" {
				t.Fatalf("keyword search must remain one boolean leaf: %+v", ExtractConditions(query).Expression)
			}
			checkLEQLTripleJSONRoundTrip(t, query, value)
		})
	}
}

func TestTripleQuotedKeywordBooleanBoundaries(t *testing.T) {
	search := ExtractConditions(`where("""threat AND admin OR user""")`)
	if len(search.Errors) != 0 || len(search.Conditions) != 1 || search.Conditions[0].Value != "threat AND admin OR user" || literalParseShape(search.Expression) != "0" {
		t.Fatalf("boolean text inside quoted search was parsed as operators: %+v", search)
	}
	combined := ExtractConditions(`where("""needle OR x""" OR status=200)`)
	if len(combined.Errors) != 0 || len(combined.Conditions) != 2 || combined.Conditions[0].Value != "needle OR x" || literalParseShape(combined.Expression) != "or(0,1)" {
		t.Fatalf("quoted keyword and outer boolean grouping: %+v", combined)
	}
}

func TestTripleQuotedKeywordPreservesAuthoredContent(t *testing.T) {
	const value = "single ' and double \"; backslash \\\\; Unicode é😀\nsecond line"
	for _, query := range []string{
		`where("""single ' and double "; backslash \\; Unicode é😀` + "\n" + `second line""")`,
		`where('''single ' and double "; backslash \\; Unicode é😀` + "\n" + `second line''')`,
	} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].Value != value {
			t.Fatalf("%s: %+v", query, result)
		}
	}
}

func TestTripleQuotedKeywordSearchDoesNotChangeComparisons(t *testing.T) {
	for _, query := range []string{
		`where(message="don’t stop “the thing” /y")`,
		`where(message='''don’t stop “the thing” /y''')`,
		`where(message="""don’t stop “the thing” /y""")`,
	} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 {
			t.Fatalf("%s: %+v", query, result)
		}
		condition := result.Conditions[0]
		if condition.Field != "message" || condition.Operator != "=" || condition.Value != "don’t stop “the thing” /y" {
			t.Fatalf("%s: %+v", query, condition)
		}
	}
}

func TestTripleQuotedKeywordMalformedInputAndBudget(t *testing.T) {
	for _, query := range []string{`where("""unterminated)`, `where('''unterminated)`} {
		for name, result := range map[string]*ParseResult{
			"extract": ExtractConditions(query),
			"context": ExtractConditionsContext(context.Background(), query),
		} {
			if len(result.Errors) == 0 || len(result.Conditions) != 0 {
				t.Fatalf("%s silently accepted malformed %s: %+v", name, query, result)
			}
		}
		semantic := AnalyzeQueryContext(context.Background(), query)
		if len(semantic.Errors) == 0 || len(semantic.Conditions) != 0 {
			t.Fatalf("malformed semantic input was accepted: %+v", semantic)
		}
	}

	const query = `where("""bounded search term""")`
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := ExtractConditionsContext(ctx, query); len(got.Errors) != 1 || !strings.Contains(got.Errors[0], "context canceled") || len(got.Conditions) != 0 {
		t.Fatalf("canceled extraction returned partial result: %+v", got)
	}
	if got := AnalyzeQueryContext(ctx, query); len(got.Errors) != 1 || !strings.Contains(got.Errors[0], "context canceled") || len(got.Conditions) != 0 {
		t.Fatalf("canceled analysis returned partial result: %+v", got)
	}
	limits := defaultParseLimits()
	limits.maxWork = 1
	if got := extractConditionsContextWithOptions(context.Background(), query, limits, Options{}); len(got.Errors) != 1 || !strings.Contains(got.Errors[0], "work budget") || len(got.Conditions) != 0 {
		t.Fatalf("budget-limited extraction returned partial result: %+v", got)
	}
}

func checkLEQLTripleJSONRoundTrip(t *testing.T, query, value string) {
	t.Helper()
	parsedData, err := json.Marshal(ExtractConditions(query))
	if err != nil {
		t.Fatal(err)
	}
	var parsed ParseResult
	if err := json.Unmarshal(parsedData, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Errors) != 0 || len(parsed.Conditions) != 1 || parsed.Conditions[0].Value != value || literalParseShape(parsed.Expression) != "0" {
		t.Fatalf("parse JSON round-trip: %+v", parsed)
	}
	semanticData, err := json.Marshal(AnalyzeQuery(query))
	if err != nil {
		t.Fatal(err)
	}
	var semantic SemanticQuery
	if err := json.Unmarshal(semanticData, &semantic); err != nil {
		t.Fatal(err)
	}
	if len(semantic.Errors) != 0 || len(semantic.Conditions) != 1 || semantic.Conditions[0].Value != value || semantic.Expression == nil || semantic.Expression.Operator != BooleanCondition || semantic.Expression.Condition == nil || semantic.Expression.Condition.Value != value {
		t.Fatalf("semantic JSON round-trip: %+v", semantic)
	}
}
