package leql

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/antlr4-go/antlr/v4"
)

// Rapid7 documents obj.field1/ as a nested-key presence predicate. These
// Boolean rows model obj.field1 presence (including null or empty values),
// and an independently present scalar obj.0.field matching yes. Expected
// functions are independent of the extracted tree.
// https://docs.rapid7.com/insightidr/components-for-building-a-query/#key-expressions
func TestSlashKeyPresenceTruth(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  func(bool, bool) bool
	}{
		{`where(obj.field1/)`, func(a, b bool) bool { return a }},
		{`where(NOT obj.field1/)`, func(a, b bool) bool { return !a }},
		{`where(NOT (obj.field1/ OR obj.0.field=yes))`, func(a, b bool) bool { return !a && !b }},
		{`where(obj.field1/ AND NOT obj.0.field=yes)`, func(a, b bool) bool { return a && !b }},
		{`where(NOT NOT obj.field1/ OR obj.0.field=yes, loose)`, func(a, b bool) bool { return a || b }},
	} {
		for api, parse := range exclusionParseAPIs() {
			r := parse(tc.query)
			if len(r.Errors) > 0 {
				t.Fatalf("%s %s: %v", api, tc.query, r.Errors)
			}
			for _, c := range r.Conditions {
				if c.Field == "obj.field1" && (c.Operator != "exists" || c.Value != "" || c.RHS != nil) {
					t.Fatalf("%s presence metadata: %+v", api, c)
				}
			}
			for mask := 0; mask < 4; mask++ {
				a, b := mask&1 != 0, mask&2 != 0
				if evalAllStringParse(t, r.Expression, r.Conditions, map[string]bool{"obj.field1": a, "obj.0.field": b}) != tc.want(a, b) {
					t.Fatalf("%s %s mask%d", api, tc.query, mask)
				}
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			r := analyze(tc.query)
			if len(r.Errors) > 0 {
				t.Fatalf("%s %s: %v", api, tc.query, r.Errors)
			}
			for mask := 0; mask < 4; mask++ {
				a, b := mask&1 != 0, mask&2 != 0
				if evalAllStringSemantic(t, r.Expression, map[string]bool{"obj.field1": a, "obj.0.field": b}) != tc.want(a, b) {
					t.Fatalf("%s %s mask%d", api, tc.query, mask)
				}
			}
		}
	}
}

func TestSlashKeyPresenceRegexAndLiteralBoundaries(t *testing.T) {
	for _, tc := range []struct {
		query               string
		fields, ops, values []string
	}{
		{`where(obj.field1/ AND other=yes)`, []string{"obj.field1", "other"}, []string{"exists", "="}, []string{"", "yes"}},
		{`where(obj.field1/ OR other=yes)`, []string{"obj.field1", "other"}, []string{"exists", "="}, []string{"", "yes"}},
		{`where(/error/i AND obj.field1/)`, []string{"", "obj.field1"}, []string{"regex", "exists"}, []string{"error", ""}},
		{`where("obj.field1/")`, []string{""}, []string{"keyword"}, []string{"obj.field1/"}},
		{`where(x="obj.field1/")`, []string{"x"}, []string{"="}, []string{"obj.field1/"}},
		{`where(obj.field1)`, []string{""}, []string{"keyword"}, []string{"obj.field1"}},
		{`where(obj.field1 /x/i)`, []string{"", ""}, []string{"keyword", "regex"}, []string{"obj.field1", "x"}},
		{`where(obj.*.field1/)`, []string{"obj.*.field1"}, []string{"exists"}, []string{""}},
	} {
		for api, parse := range exclusionParseAPIs() {
			r := parse(tc.query)
			if len(r.Errors) > 0 || len(r.Conditions) != len(tc.ops) {
				t.Fatalf("%s %s: %+v", api, tc.query, r)
			}
			for i, c := range r.Conditions {
				if c.Field != tc.fields[i] || c.Operator != tc.ops[i] || c.Value != tc.values[i] {
					t.Fatalf("%s %s condition%d: %+v", api, tc.query, i, c)
				}
			}
		}
	}
	for _, query := range []string{`where(obj.field1/"tail")`, `where("prefix"obj.field1/)`, `where(obj.field1/(x=yes))`, `where(obj.field1//x/)`, `where(/x/obj.field1/)`, `where(x=obj.field1/)`, `where(obj.field\ name/)`, `where("obj.field1"/)`} {
		for api, parse := range exclusionParseAPIs() {
			if r := parse(query); len(r.Errors) == 0 {
				t.Fatalf("%s silently accepted %s: %+v", api, query, r)
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			if r := analyze(query); len(r.Errors) == 0 {
				t.Fatalf("%s silently accepted %s: %+v", api, query, r)
			}
		}
	}
}

func TestSlashKeyPresenceNativeTokensAndOptions(t *testing.T) {
	const prefix = `where("é😀" AND `
	const path = "obj.01.Field/"
	lexer := NewLEQLLexer(antlr.NewInputStream(prefix + path + ")"))
	var presence antlr.Token
	for token := lexer.NextToken(); token.GetTokenType() != antlr.TokenEOF; token = lexer.NextToken() {
		if token.GetTokenType() == LEQLLexerKEY_EXISTS {
			presence = token
		}
	}
	if presence == nil || presence.GetText() != path || presence.GetStart() != utf8.RuneCountInString(prefix) || presence.GetColumn() != utf8.RuneCountInString(prefix) {
		t.Fatalf("native source identity: %v", presence)
	}
	// Existing generated token constants and the existing context getter survive.
	if LEQLLexerESCAPED_BARE_VALUE != 79 || LEQLLexerKEY_EXISTS != 80 {
		t.Fatal("existing token IDs changed")
	}
	parser := NewLEQLParser(antlr.NewCommonTokenStream(NewLEQLLexer(antlr.NewInputStream("obj.01.Field/")), antlr.TokenDefaultChannel))
	condition, ok := parser.Condition().(*FieldExistsConditionContext)
	if !ok || condition.KEY_EXISTS() == nil || condition.IDENTIFIER() != nil {
		t.Fatalf("presence context: %T", condition)
	}
	for _, opts := range []Options{{}, {KnownFields: []string{"obj.01.Field"}}} {
		r := ExtractConditionsWithOptions("where(/ok/i AND obj.01.Field/)", opts)
		if len(r.Errors) > 0 || len(r.Conditions) != 2 || r.Conditions[1].Field != "obj.01.Field" || r.Conditions[1].Operator != "exists" || r.Conditions[0].Field != "" || r.Conditions[0].Operator != "regex" {
			t.Fatalf("explicit presence absorbed regex: %+v", r)
		}
	}
}

func TestSlashKeyPresenceResourceFailures(t *testing.T) {
	const query = "where(obj.field1/ AND obj.field2=yes)"
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for api, r := range map[string]*ParseResult{"context": ExtractConditionsContext(ctx, query), "context options": ExtractConditionsContextWithOptions(ctx, query, Options{})} {
		if len(r.Errors) == 0 || len(r.Conditions) != 0 || r.Expression != nil {
			t.Fatalf("%s cancellation returned partial result: %+v", api, r)
		}
	}
	for api, r := range map[string]*SemanticQuery{"context": AnalyzeQueryContext(ctx, query), "context options": AnalyzeQueryContextWithOptions(ctx, query, Options{})} {
		if len(r.Errors) == 0 || len(r.Conditions) != 0 || r.Expression != nil {
			t.Fatalf("%s cancellation returned partial result: %+v", api, r)
		}
	}
	limits := defaultParseLimits()
	limits.maxTokens = 4
	r := extractConditionsContext(context.Background(), query, limits)
	if !strings.Contains(strings.Join(r.Errors, " "), "token count") || len(r.Conditions) != 0 || r.Expression != nil {
		t.Fatalf("token budget: %+v", r)
	}
	limits = defaultParseLimits()
	limits.maxOutputItems = 1
	r = extractConditionsContext(context.Background(), query, limits)
	if !strings.Contains(strings.Join(r.Errors, " "), "output items") || len(r.Conditions) != 0 || r.Expression != nil {
		t.Fatalf("output budget: %+v", r)
	}
}

func TestSlashKeyPresencePreservesAmbiguousRegex(t *testing.T) {
	for _, tc := range []struct{ query, pattern string }{
		{`where(obj.field1/bar/)`, `bar`},
		{`where(obj.field1/ bar /)`, ` bar `},
		{`where(obj.field1/ AND obj.field2/)`, ` AND obj.field2`},
		{`where(obj.field1/ OR obj.field2/)`, ` OR obj.field2`},
	} {
		for _, known := range []bool{false, true} {
			opts := Options{}
			if known {
				opts.KnownFields = []string{"obj.field1"}
			}
			r := ExtractConditionsWithOptions(tc.query, opts)
			if len(r.Errors) > 0 {
				t.Fatalf("legacy regex %s: %v", tc.query, r.Errors)
			}
			if known {
				if len(r.Conditions) != 1 || r.Conditions[0].Field != "obj.field1" || r.Conditions[0].Operator != "=~" || r.Conditions[0].Value != tc.pattern {
					t.Fatalf("known field regex changed: %+v", r)
				}
			} else {
				if len(r.Conditions) != 2 || r.Conditions[0].Operator != "keyword" || r.Conditions[1].Operator != "regex" || r.Conditions[1].Value != tc.pattern {
					t.Fatalf("keyword plus regex changed: %+v", r)
				}
			}
		}
	}
}
