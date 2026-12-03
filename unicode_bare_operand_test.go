package leql

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/antlr4-go/antlr/v4"
)

func TestUnicodeBareOperandsMatchQuotedOperands(t *testing.T) {
	for _, tc := range []struct{ bare, quoted string }{
		{`where(échec AND failed)`, `where("échec" AND "failed")`},
		{`where(status=crème OR message CONTAINS Δοκιμή)`, `where(status="crème" OR message CONTAINS "Δοκιμή")`},
		{`where(label IN [café, 安全, naïve])`, `where(label IN ["café", "安全", "naïve"])`},
		{`where(用户=δοκιμή_42 AND path CONTAINS café)`, `where(用户="δοκιμή_42" AND path CONTAINS "café")`},
		{`where(path=café\ world)`, `where(path="café world")`},
	} {
		t.Run(tc.bare, func(t *testing.T) {
			parsed, quoted := ExtractConditions(tc.bare), ExtractConditions(tc.quoted)
			if len(parsed.Errors) != 0 || !reflect.DeepEqual(conditionSignatures(parsed.Conditions), conditionSignatures(quoted.Conditions)) {
				t.Fatalf("bare conditions/errors differ from quoted operand: bare=%+v quoted=%+v", parsed, quoted)
			}
			semantic, quotedSemantic := AnalyzeQuery(tc.bare), AnalyzeQuery(tc.quoted)
			if len(semantic.Errors) != 0 || !reflect.DeepEqual(conditionSignatures(semantic.Conditions), conditionSignatures(quotedSemantic.Conditions)) {
				t.Fatalf("semantic conditions/errors differ from quoted operand: bare=%+v quoted=%+v", semantic, quotedSemantic)
			}
			if semantic.Expression == nil || quotedSemantic.Expression == nil || !reflect.DeepEqual(semantic.Expression, quotedSemantic.Expression) {
				t.Fatalf("expression missing: bare=%+v quoted=%+v", semantic, quotedSemantic)
			}
		})
	}
}

func TestUnicodeBareOperandKeepsBooleanAndReservedWordBoundaries(t *testing.T) {
	for _, tc := range []struct {
		query      string
		logicalOps []string
	}{
		{`where(échec AND status=crème OR 用户=安全)`, []string{"AND", "AND", "OR"}},
		{`where(échec and status=crème)`, []string{"AND", "AND"}},
	} {
		parsed, semantic := ExtractConditions(tc.query), AnalyzeQuery(tc.query)
		if len(parsed.Errors)+len(semantic.Errors) != 0 || len(parsed.Conditions) != len(tc.logicalOps) || len(semantic.Conditions) != len(tc.logicalOps) {
			t.Fatalf("Unicode operands changed Boolean token boundaries: parsed=%+v semantic=%+v", parsed, semantic)
		}
		for i, want := range tc.logicalOps {
			if parsed.Conditions[i].LogicalOp != want || semantic.Conditions[i].LogicalOp != want {
				t.Fatalf("ASCII Boolean delimiter changed at condition %d: parsed=%+v semantic=%+v", i, parsed.Conditions, semantic.Conditions)
			}
		}
	}
	for _, query := range []string{
		`where(status=AND)`,
		`where(status=OR)`,
		`where(foo€bar)`,
		`where(foo bar)`,
		`where(́name)`,
		`where(foo-́)`,
		`where(foo.́bar)`,
		`where(path=café\ world"tail")`,
		`where(${échec})`,
	} {
		if parsed, semantic := ExtractConditions(query), AnalyzeQuery(query); len(parsed.Errors) == 0 || len(semantic.Errors) == 0 {
			t.Fatalf("reserved word or punctuation was accepted as bare operand: %q parsed=%+v semantic=%+v", query, parsed, semantic)
		}
	}
	for _, query := range []string{`where(status="AND")`, `where(status="foo€bar")`} {
		parsed, semantic := ExtractConditions(query), AnalyzeQuery(query)
		if len(parsed.Errors) != 0 || len(semantic.Errors) != 0 {
			t.Fatalf("quoted reserved value rejected: parsed=%+v semantic=%+v", parsed, semantic)
		}
	}
}

func TestUnicodeBareWordsKeepFieldAndKeyPresenceRoles(t *testing.T) {
	for _, tc := range []struct {
		query, operator string
		kind            OperandKind
	}{
		{`where(field=δοκιμή)`, "=", OperandString},
		{`where(field==δοκιμή)`, "==", OperandField},
	} {
		parsed, semantic := ExtractConditions(tc.query), AnalyzeQuery(tc.query)
		if len(parsed.Errors)+len(semantic.Errors) != 0 || len(parsed.Conditions) != 1 || len(semantic.Conditions) != 1 {
			t.Fatalf("Unicode comparison rejected: parsed=%+v semantic=%+v", parsed, semantic)
		}
		for api, condition := range map[string]Condition{"extract": parsed.Conditions[0], "analyze": semantic.Conditions[0]} {
			if condition.Operator != tc.operator || condition.RHS == nil || condition.RHS.Kind != tc.kind || condition.RHS.Value != "δοκιμή" {
				t.Fatalf("%s changed Unicode RHS role: %+v", api, condition)
			}
		}
	}
	query := `where(用户/ AND status=crème)`
	parsed, semantic := ExtractConditions(query), AnalyzeQuery(query)
	if len(parsed.Errors)+len(semantic.Errors) != 0 || len(parsed.Conditions) != 2 || len(semantic.Conditions) != 2 {
		t.Fatalf("Unicode key-presence boundary: parsed=%+v semantic=%+v", parsed, semantic)
	}
	for api, conditions := range map[string][]Condition{"extract": parsed.Conditions, "analyze": semantic.Conditions} {
		if conditions[0].Field != "用户" || conditions[0].Operator != "exists" || conditions[1].Field != "status" || conditions[1].Value != "crème" {
			t.Fatalf("%s Unicode key-presence semantics changed: %+v", api, conditions)
		}
	}
}

func TestUnicodeIdentifierTokenPreservesTextAndRuneOffsets(t *testing.T) {
	const prefix = `where("é" AND `
	const word = "用户"
	lexer := NewLEQLLexer(antlr.NewInputStream(prefix + word + ")"))
	for token := lexer.NextToken(); token.GetTokenType() != antlr.TokenEOF; token = lexer.NextToken() {
		if token.GetText() != word {
			continue
		}
		start := utf8.RuneCountInString(prefix)
		if token.GetTokenType() != LEQLLexerIDENTIFIER || token.GetStart() != start || token.GetStop() != start+utf8.RuneCountInString(word)-1 || token.GetColumn() != start {
			t.Fatalf("Unicode token lost source identity: type=%d text=%q start=%d stop=%d column=%d", token.GetTokenType(), token.GetText(), token.GetStart(), token.GetStop(), token.GetColumn())
		}
		return
	}
	t.Fatal("Unicode identifier token not found")
}

func TestUnicodeBareWordRejectsAdjacentPhraseButKeepsBestEffort(t *testing.T) {
	for _, query := range []string{`where(path=foo"tail")`, `where(path=café"tail")`} {
		parsed, semantic := ExtractConditions(query), AnalyzeQuery(query)
		if len(parsed.Errors) == 0 || len(semantic.Errors) == 0 || !parsed.ExpressionIncomplete || !semantic.ExpressionIncomplete || parsed.Expression != nil || semantic.Expression != nil || len(parsed.Conditions) != 2 || len(semantic.Conditions) != 2 {
			t.Fatalf("bare word adjacency must be incomplete: parsed=%+v semantic=%+v", parsed, semantic)
		}
		if parsed.Conditions[0].Field != "path" || parsed.Conditions[0].Value == "" || parsed.Conditions[1].Operator != "keyword" || parsed.Conditions[1].Value != "tail" {
			t.Fatalf("adjacent phrase was reinterpreted: %+v", parsed.Conditions)
		}
	}
}

func TestUnicodeBareOperandsHonorContextAndWorkLimits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := ExtractConditionsContext(ctx, `where(status=crème)`); len(got.Errors) == 0 || len(got.Conditions) != 0 {
		t.Fatalf("canceled extraction: %+v", got)
	}
	if got := AnalyzeQueryContext(ctx, `where(status=crème)`); len(got.Errors) == 0 || len(got.Conditions) != 0 {
		t.Fatalf("canceled analysis: %+v", got)
	}
	long := strings.Repeat("é", 256)
	limits := defaultParseLimits()
	limits.maxInputBytes = 1 << 20
	limits.maxWork = 8
	if got := extractConditionsContextWithOptions(context.Background(), `where(status=`+long+`)`, limits, Options{}); len(got.Errors) == 0 {
		t.Fatalf("long Unicode operand ignored work limit: %+v", got)
	}
	if got := analyzeQueryContextWithOptions(context.Background(), `where(status=`+long+`)`, limits, Options{}); len(got.Errors) == 0 {
		t.Fatalf("semantic analysis ignored Unicode operand work limit: %+v", got)
	}
}

func conditionSignatures(conditions []Condition) [][6]string {
	result := make([][6]string, 0, len(conditions))
	for _, condition := range conditions {
		rhsKind, rhsValue := "", ""
		if condition.RHS != nil {
			rhsKind, rhsValue = string(condition.RHS.Kind), condition.RHS.Value
		}
		if condition.RHS != nil && len(condition.RHS.Items) > 0 {
			values := make([]string, len(condition.RHS.Items))
			for i, item := range condition.RHS.Items {
				values[i] = string(item.Kind) + ":" + item.Value
			}
			rhsValue += "[" + strings.Join(values, ",") + "]"
		}
		result = append(result, [6]string{condition.Field, condition.Operator, condition.Value, condition.LogicalOp, rhsKind, rhsValue})
	}
	return result
}
