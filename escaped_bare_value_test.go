package leql

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
)

// Rapid7 explicitly documents the escaped bare path and quoted path as
// equivalent: https://docs.rapid7.com/insightidr/components-for-building-a-query/#special-characters
func TestEscapedBareValues(t *testing.T) {
	for _, tc := range []struct{ bare, quoted, value string }{
		{`C:\\Windows`, `"C:\Windows"`, `C:\Windows`},
		{`C:\\Windows\\System32`, `"C:\Windows\System32"`, `C:\Windows\System32`},
		{`hello\ world`, `"hello world"`, `hello world`},
		{`café\ 😀`, `"café 😀"`, `café 😀`},
		{`foo\(bar\)`, `"foo(bar)"`, `foo(bar)`},
		{`a\,b\=c`, `"a,b=c"`, `a,b=c`},
		{`a\"b`, `'a"b'`, `a"b`},
		{`a\'b`, `"a'b"`, `a'b`},
		{`a\/b`, `"a/b"`, `a/b`},
		{`a\+b`, `"a+b"`, `a+b`},
	} {
		t.Run(tc.bare, func(t *testing.T) {
			bare, quoted := ExtractConditions(`where(path=`+tc.bare+`)`), ExtractConditions(`where(path=`+tc.quoted+`)`)
			if len(bare.Errors)+len(quoted.Errors) != 0 || len(bare.Conditions) != 1 || len(quoted.Conditions) != 1 {
				t.Fatalf("bare=%+v quoted=%+v", bare, quoted)
			}
			if bare.Conditions[0].Value != tc.value || !reflect.DeepEqual(bare.Conditions, quoted.Conditions) {
				t.Fatalf("escaped/quoted values differ: bare=%+v quoted=%+v", bare.Conditions, quoted.Conditions)
			}
			semantic := AnalyzeQuery(`where(path=` + tc.bare + `)`)
			if len(semantic.Errors) != 0 || !reflect.DeepEqual(semantic.Conditions, bare.Conditions) || semantic.Expression == nil || semantic.Expression.Condition == nil || semantic.Expression.Condition.RHS == nil || semantic.Expression.Condition.RHS.Kind != OperandString {
				t.Fatalf("semantic provenance lost: %+v", semantic)
			}
		})
	}
}

func TestEscapedBareValueContexts(t *testing.T) {
	for _, query := range []string{
		`where(path CONTAINS C:\\Windows AND user="alice")`,
		`where(path=C:\\Windows OR user="alice")`,
		`where(NOT path=C:\\Windows)`,
		`where(path=NOCASE(C:\\Windows))`,
		`where(path IN [C:\\Windows,"C:\Windows",D:\\Temp])`,
		`where(ALL(path,other)=C:\\Windows)`,
		`where(C:\\Windows)`,
	} {
		t.Run(query, func(t *testing.T) {
			parsed, semantic := ExtractConditions(query), AnalyzeQuery(query)
			if len(parsed.Errors)+len(semantic.Errors) != 0 || len(parsed.Conditions) == 0 || !reflect.DeepEqual(parsed.Conditions, semantic.Conditions) {
				t.Fatalf("escaped context rejected: %+v / %+v", parsed, semantic)
			}
			quotedQuery := strings.ReplaceAll(query, `C:\\Windows`, `"C:\Windows"`)
			quoted := ExtractConditions(quotedQuery)
			if !reflect.DeepEqual(parsed, quoted) {
				t.Fatalf("context semantics differ from quoted form: bare=%+v quoted=%+v", parsed, quoted)
			}
			value := parsed.Conditions[0].Value
			if rhs := parsed.Conditions[0].RHS; rhs != nil && rhs.Kind == OperandList {
				value = rhs.Items[0].Value
			}
			if value != `C:\Windows` {
				t.Fatalf("bare text not decoded: %+v", parsed.Conditions)
			}
		})
	}
}

func TestEscapedBareValuesKeepSyntaxBoundaries(t *testing.T) {
	for _, query := range []string{
		`where(path=foo\) OR other=1)`,
		`where(path=C:\\Windows AND ip=IP(192.168.0.0/24)) calculate(sum:size)`,
		`where(path=C:\\Windows AND message=~/C:\\Windows/i)`,
		`where(path IN [C:\\Windows,192.168.0.0/24,/foo/i])`,
	} {
		if got := ExtractConditions(query); len(got.Errors) != 0 || len(got.Conditions) == 0 {
			t.Fatalf("syntax boundary: %q %+v", query, got)
		}
	}
	for _, query := range []string{`where(path=C:\Windows)`, `where(path=foo\)`, "where(path=foo\\\nbar)"} {
		if got := ExtractConditions(query); len(got.Errors) == 0 {
			t.Fatalf("unsupported/incomplete escape accepted: %q %+v", query, got)
		}
	}
	// An escaped literal stays a string, and cannot impersonate a field RHS.
	if got := ExtractConditions(`where(path==C:\\Windows)`); len(got.Errors) == 0 {
		t.Fatalf("escaped string became a key reference: %+v", got)
	}
}

func TestEscapedBareValueBudgets(t *testing.T) {
	// Escaped delimiters belong to one literal and must not count as syntax nesting.
	value := strings.Repeat(`\(x\)`, 32)
	if got := ExtractConditions("where(path=" + value + ")"); len(got.Errors) != 0 || len(got.Conditions) != 1 || got.Conditions[0].Value != strings.Repeat("(x)", 32) {
		t.Fatalf("escaped literal consumed nesting: %+v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := ExtractConditionsContext(ctx, `where(path=C:\\Windows)`); len(got.Errors) == 0 || len(got.Conditions) != 0 {
		t.Fatalf("canceled escape parse: %+v", got)
	}
	limits := defaultParseLimits()
	limits.maxWork = 2
	budget, cancel := newParseBudget(context.Background(), limits)
	defer cancel()
	defer func() {
		if value := recover(); value == nil {
			t.Fatal("escape decoding ignored work budget")
		}
	}()
	decodeEscapedBareValue(`foo\ bar`, budget)
}

func TestEscapedBareTokenPreservesAuthoredText(t *testing.T) {
	const text = `C:\\Windows\\System32`
	lexer := NewLEQLLexer(antlr.NewInputStream(text))
	token := lexer.NextToken()
	if token.GetTokenType() != LEQLLexerESCAPED_BARE_VALUE || token.GetText() != text || lexer.NextToken().GetTokenType() != antlr.TokenEOF {
		t.Fatalf("escaped token lost source/provenance: %v", token)
	}
}

func TestEscapedBareOperandKindsStayLiteral(t *testing.T) {
	for _, tc := range []struct{ source, value string }{
		{`\+42`, `+42`},
		{`\/foo\/`, `/foo/`},
		{`192.168.0.0\/24`, `192.168.0.0/24`},
		{`\$\{name\}`, `${name}`},
	} {
		got := ExtractConditions("where(value=" + tc.source + ")")
		if len(got.Errors) != 0 || len(got.Conditions) != 1 || got.Conditions[0].RHS == nil || got.Conditions[0].RHS.Kind != OperandString || got.Conditions[0].RHS.Value != tc.value {
			t.Fatalf("escaped source acquired executable syntax: %q %+v", tc.source, got)
		}
	}
}

func TestEscapedBareValuesRequireCompleteBoundaries(t *testing.T) {
	for _, query := range []string{
		`where(path=hello\ world/foo/)`,
		`where(path=hello\ world"tail")`,
		`where(path=hello\ world(other=1))`,
		`where(path=hello\ world/*tail*/)`,
		`where(path=hello\ /foo/)`,
		`where(path="head"hello\ world)`,
		`where(path=/head/hello\ world)`,
		`where(label="é😀" AND path=hello\ world/foo/)`,
	} {
		t.Run(query, func(t *testing.T) {
			ctx := context.Background()
			errors := [][]string{
				ExtractConditions(query).Errors, ExtractConditionsContext(ctx, query).Errors,
				ExtractConditionsWithOptions(query, Options{}).Errors, ExtractConditionsContextWithOptions(ctx, query, Options{}).Errors,
				AnalyzeQuery(query).Errors, AnalyzeQueryContext(ctx, query).Errors,
				AnalyzeQueryWithOptions(query, Options{}).Errors, AnalyzeQueryContextWithOptions(ctx, query, Options{}).Errors,
			}
			for api, errs := range errors {
				if len(errs) == 0 {
					t.Errorf("API %d silently split escaped value: %q", api, query)
				}
			}
		})
	}
	for _, query := range []string{
		`where(path=hello\ world /foo/)`,
		`where(path=hello\ world "tail")`,
		`where(path=hello\ world (other=1))`,
		`where(path=hello\ world /*tail*/)`,
		`where(label="é😀" AND path=hello\ world /foo/)`,
	} {
		parsed, semantic := ExtractConditions(query), AnalyzeQuery(query)
		wantCount := 2
		if strings.Contains(query, "label=") {
			wantCount = 3
		}
		if len(parsed.Errors)+len(semantic.Errors) != 0 || len(parsed.Conditions) != wantCount || !reflect.DeepEqual(parsed.Conditions, semantic.Conditions) {
			t.Fatalf("separated expressions changed: %q %+v / %+v", query, parsed, semantic)
		}
	}
}
