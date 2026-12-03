package leql

import (
	"context"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
)

func TestPrefixHyphenNegatesExpressionWithoutConsumingValueHyphens(t *testing.T) {
	queries := []string{
		`where(-user=admin)`,
		`where(-error)`,
		`where(-/error/i)`,
		`where(-ip=192.168.1.1)`,
		`where(status=-5)`,
		`where(group CONTAINS -job-admins)`,
		`where(args=--no-sandbox)`,
		`where("-user"=admin)`,
		`where(user-name=-job-admins)`,
		`where( -user=admin )`,
		`where(-error, loose)`,
		`from(-source) where(-error OR status=-5)`,
		`where(-((user=admin AND status=200)))`,
	}
	for _, query := range queries {
		t.Run(query, func(t *testing.T) {
			ctx := context.Background()
			results := []*ParseResult{ExtractConditions(query), ExtractConditionsContext(ctx, query), ExtractConditionsWithOptions(query, Options{}), ExtractConditionsContextWithOptions(ctx, query, Options{})}
			semantics := []*SemanticQuery{AnalyzeQuery(query), AnalyzeQueryContext(ctx, query), AnalyzeQueryWithOptions(query, Options{}), AnalyzeQueryContextWithOptions(ctx, query, Options{})}
			for i, result := range results {
				if len(result.Errors) != 0 {
					t.Fatalf("parse %d errors: %+v", i, result.Errors)
				}
				if query == `where(status=-5)` && (len(result.Conditions) != 1 || result.Conditions[0].Negated || result.Conditions[0].Value != "-5") {
					t.Fatalf("negative number changed: %+v", result.Conditions)
				}
				if query == `where(group CONTAINS -job-admins)` && (len(result.Conditions) != 1 || result.Conditions[0].Negated || result.Conditions[0].Value != "-job-admins") {
					t.Fatalf("hyphenated RHS changed: %+v", result.Conditions)
				}
				if query == `where(args=--no-sandbox)` && (len(result.Conditions) != 1 || result.Conditions[0].Negated || result.Conditions[0].Value != "--no-sandbox") {
					t.Fatalf("double-hyphen RHS changed: %+v", result.Conditions)
				}
				if query == `where("-user"=admin)` && (len(result.Conditions) != 1 || result.Conditions[0].Field != "-user" || result.Conditions[0].Negated) {
					t.Fatalf("quoted field changed: %+v", result.Conditions)
				}
				if query == `where(-user=admin)` && (len(result.Conditions) != 1 || result.Conditions[0].Field != "user" || !result.Conditions[0].Negated) {
					t.Fatalf("prefix negation not applied: %+v", result.Conditions)
				}
				if query == `where(-error)` || query == `where(-/error/i)` || query == `where(-ip=192.168.1.1)` {
					if len(result.Conditions) != 1 || !result.Conditions[0].Negated {
						t.Fatalf("prefix negation not applied: %+v", result.Conditions)
					}
				}
				if query == `where(-error, loose)` && (len(result.Conditions) != 1 || !result.Conditions[0].Negated || !result.Conditions[0].Loose) {
					t.Fatalf("loose prefix negation not preserved: %+v", result.Conditions)
				}
				if query == `from(-source) where(-error OR status=-5)` && (result.From == nil || len(result.From.Conditions) != 1 || !result.From.Conditions[0].Negated) {
					t.Fatalf("FROM prefix negation not preserved: %+v", result.From)
				}
				if query == `where(-((user=admin AND status=200)))` && (len(result.Conditions) != 2 || !result.Conditions[0].Negated || !result.Conditions[1].Negated || result.Expression == nil || result.Expression.Operator != BooleanOr) {
					t.Fatalf("grouped prefix negation not preserved: %+v / %+v", result.Conditions, result.Expression)
				}
			}
			for i, semantic := range semantics {
				if len(semantic.Errors) != 0 {
					t.Fatalf("analyze %d errors: %+v", i, semantic.Errors)
				}
			}
		})
	}
}

func TestPrefixHyphenGeneratedContextKeepsSourceSpan(t *testing.T) {
	query := `where( -user=admin)`
	lexer := NewLEQLLexer(antlr.NewInputStream(query))
	parser := NewLEQLParser(antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel))
	tree := parser.Query()
	ctx, ok := tree.WhereClause().Expression().(*PrefixHyphenExprContext)
	if !ok {
		t.Fatalf("expected prefix hyphen context, got %T", tree.WhereClause().Expression())
	}
	if got, want := ctx.GetStart().GetStart(), strings.Index(query, "-user"); got != want {
		t.Fatalf("prefix context starts at %d, want %d", got, want)
	}
}

func TestPrefixHyphenAndLiteralHyphenLexingBoundaries(t *testing.T) {
	for _, query := range []string{`where(-foo\+bar)`, `where(-192.168.1.1)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || !result.Conditions[0].Negated {
			t.Errorf("prefix hyphen should negate %q: %+v", query, result)
		}
	}

	for _, value := range []string{"-not", "-and", "-or", "-where", "-in", "-contains", "-min", "-asc", "--no-sandbox", "-192.168.1.1/24"} {
		query := `where(value=` + value + `)`
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].Negated || result.Conditions[0].Value != value {
			t.Errorf("hyphenated RHS %q changed: %+v", value, result)
		}
	}
	escaped := ExtractConditions(`where(value=-foo\+bar)`)
	if len(escaped.Errors) != 0 || len(escaped.Conditions) != 1 || escaped.Conditions[0].Negated || escaped.Conditions[0].Value != "-foo+bar" {
		t.Errorf("escaped hyphenated RHS changed: %+v", escaped)
	}
	list := ExtractConditions(`where(value IN [-not,-and,-contains])`)
	if len(list.Errors) != 0 || len(list.Conditions) != 1 || list.Conditions[0].Negated || len(list.Conditions[0].Alternatives) != 3 {
		t.Errorf("hyphenated list RHS changed: %+v", list)
	}

	for _, query := range []string{`where(status=- foo)`, `where(status=- - foo)`, "where(status=-\tfoo)"} {
		result := ExtractConditions(query)
		if len(result.Errors) == 0 || !result.ExpressionIncomplete {
			t.Errorf("spaced RHS hyphens should fail closed for %q: %+v", query, result)
		}
	}
}

func TestPrefixHyphenAfterImplicitAndOperandNegatesSecondExpression(t *testing.T) {
	for _, query := range []string{
		`where(foo -bar)`,
		`where(foo -bar=baz)`,
		`where(a=x -bar)`,
		`where((a=x) -bar)`,
		`where("foo" -bar)`,
		`where(foo -/bar/i)`,
		`where(foo -192.168.1.1)`,
	} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 2 || !result.Conditions[1].Negated {
			t.Errorf("implicit-AND prefix negation failed for %q: %+v", query, result)
		}
	}
	implicit := ExtractConditions(`where(a=x -bar)`)
	explicit := ExtractConditions(`where(a=x AND NOT bar)`)
	if len(implicit.Errors) != 0 || len(explicit.Errors) != 0 || len(implicit.Conditions) != 2 || len(explicit.Conditions) != 2 || implicit.Conditions[1].Value != explicit.Conditions[1].Value || implicit.Conditions[1].Negated != explicit.Conditions[1].Negated {
		t.Errorf("implicit prefix form differs from explicit AND NOT: %+v / %+v", implicit, explicit)
	}

	for _, query := range []string{`where(foo=-bar)`, `where(foo= -bar)`, `where(foo IN [-bar,-baz])`, `where(foo -5)`, `limit(-5)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 {
			t.Errorf("literal hyphen/numeric form %q rejected: %+v", query, result)
		}
		if len(result.Conditions) > 0 && result.Conditions[len(result.Conditions)-1].Negated {
			t.Errorf("literal hyphen/numeric form %q became negated: %+v", query, result.Conditions)
		}
	}
}

func TestPrefixHyphenImplicitAndUsesWholeOperatorToken(t *testing.T) {
	for _, query := range []string{`where(foo.in -bar)`, `where(foo.contains -bar)`, `where(domain=x.in -bar)`, `where(źIN -bar)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 2 || !result.Conditions[1].Negated {
			t.Errorf("implicit AND after identifier should negate second term in %q: %+v", query, result)
		}
	}
	for _, query := range []string{`where(foo CONTAINS -bar)`, `where(foo IN [-bar])`, `where(foo STARTS-WITH -bar)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].Negated || result.Conditions[0].Value != "-bar" {
			t.Errorf("operator RHS must remain literal in %q: %+v", query, result)
		}
	}
}

func TestPrefixHyphenImplicitAndUsesPreviousLexerToken(t *testing.T) {
	for _, query := range []string{`where(foo\+IN -bar)`, `where(foo\=CONTAINS -bar)`, `where(foo\ CONTAINS -bar)`, `where(foo\:IN -bar)`, `where(key=foo\+IN -bar)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 2 || !result.Conditions[1].Negated {
			t.Errorf("escaped bare atom should allow implicit-AND negation in %q: %+v", query, result)
		}
	}
	for _, query := range []string{`where(foo CONTAINS -bar)`, `where(foo STARTS-WITH -bar)`, `where(foo IN [-bar])`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].Negated {
			t.Errorf("operator RHS should remain literal in %q: %+v", query, result)
		}
	}
}

func TestPrefixHyphenLexerReuseAndNonExpressionParens(t *testing.T) {
	lexer := NewLEQLLexer(antlr.NewInputStream(`where(-field)`))
	first := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	first.Fill()
	lexer.SetInputStream(antlr.NewInputStream(`limit(-field)`))
	second := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	second.Fill()
	for _, token := range second.GetAllTokens() {
		if token.GetTokenType() == LEQLLexerHYPHEN {
			t.Fatalf("negative nonnumeric clause argument was treated as expression negation: %s", token.GetText())
		}
	}
	foundLiteral := false
	for _, token := range second.GetAllTokens() {
		if token.GetTokenType() == LEQLLexerLEADING_HYPHEN_BARE && token.GetText() == "-field" {
			foundLiteral = true
		}
	}
	if !foundLiteral {
		t.Fatal("expected negative nonnumeric clause argument to remain a literal token")
	}

	lexer.Reset()
	lexer.SetInputStream(antlr.NewInputStream(`where(-other)`))
	third := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	third.Fill()
	foundPrefix := false
	for _, token := range third.GetAllTokens() {
		if token.GetTokenType() == LEQLLexerHYPHEN {
			foundPrefix = true
		}
	}
	if !foundPrefix {
		t.Fatal("lexer did not reset prefix context before reuse")
	}
}

func TestPrefixHyphenPreservesClauseFieldAndAliasLiterals(t *testing.T) {
	grouped := ExtractConditions(`groupby(-field)`)
	if len(grouped.Errors) != 0 || len(grouped.GroupByFields) != 1 || grouped.GroupByFields[0] != "-field" {
		t.Errorf("hyphen-prefixed groupby field was not preserved: %+v", grouped)
	}
	selected := ExtractConditions(`select(-field) where(x=1)`)
	if len(selected.Errors) != 0 || len(selected.Projections) != 1 || selected.Projections[0].Field != "-field" {
		t.Errorf("hyphen-prefixed select field was not preserved: %+v", selected)
	}
	aliased := ExtractConditions(`select(foo AS -alias) where(x=1)`)
	if len(aliased.Errors) != 0 || len(aliased.Projections) != 1 || aliased.Projections[0].Alias != "-alias" {
		t.Errorf("hyphen-prefixed alias was not preserved: %+v", aliased)
	}
}

func TestPrefixHyphenPreservesNegativeBareClauseArguments(t *testing.T) {
	for _, query := range []string{
		`sort(asc -field)`, `sort(asc -5mb)`, `sort(asc#-field)`, `sort(asc#-5mb)`,
		`calculate(sum:-field)`, `calculate(sum:-5mb)`, `calculate(percentile(90):-5mb)`,
		`calculate(sum:-5mb) having(sum:-5mb>1)`, `calculate(percentile(90):-5mb) having(percentile(90):-5mb>1)`, `where(ALL(a,-5mb)=x)`,
		`where(a,-5mb=x)`, `where(value=-5mb)`, `where(value IN [-5mb])`, `where(-5mb=x)`,
		`groupby(-5mb)`, `select(-5mb) where(x=1)`, `select(foo AS -5mb) where(x=1)`, `select(foo AS --5) where(x=1)`,
		`groupby(-1.2.3)`, `groupby(-1.2.3.4)`, `select(foo AS -2024-01-01) where(x=1)`,
	} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 {
			t.Errorf("negative bare literal should remain accepted in %q: %+v", query, result)
		}
	}
	for query, want := range map[string]string{
		`sort(asc -field)`: `-field`,
		`sort(asc -5mb)`:   `-5mb`,
		`sort(asc#-field)`: `#-field`,
		`sort(asc#-5mb)`:   `#-5mb`,
	} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Sort) != 1 || result.Sort[0].Target != want {
			t.Errorf("sort target was not retained for %q: %+v", query, result)
		}
	}
	for query, want := range map[string]string{
		`select(foo AS -5mb) where(x=1)`: `-5mb`,
		`select(foo AS --5) where(x=1)`:  `--5`,
	} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Projections) != 1 || result.Projections[0].Alias != want {
			t.Errorf("select alias was not retained for %q: %+v", query, result)
		}
	}
	allFields := ExtractConditions(`where(ALL(a,-5mb)=x)`)
	if len(allFields.Errors) != 0 || len(allFields.Conditions) != 2 || allFields.Conditions[1].Field != "-5mb" {
		t.Errorf("negative bare ALL field was not retained: %+v", allFields)
	}
	for _, query := range []string{`select(-foo.*) where(x=1)`, `select(-foo.*.bar) where(x=1)`} {
		result := ExtractConditions(query)
		if len(result.Errors) == 0 {
			t.Errorf("unquoted wildcard should still be rejected in %q: %+v", query, result)
		}
	}
	quoted := ExtractConditions(`select("-foo.*") where(x=1)`)
	if len(quoted.Errors) != 0 || len(quoted.Projections) != 1 {
		t.Errorf("quoted wildcard handling changed: %+v", quoted)
	}
}

func TestPrefixHyphenKnownNegativeBareFields(t *testing.T) {
	options := Options{KnownFields: []string{"-5mb", "-10.2.3"}}
	for _, query := range []string{`where(-5mb)`, `where(-10.2.3)`} {
		result := ExtractConditionsWithOptions(query, options)
		want := strings.TrimSuffix(strings.TrimPrefix(query, "where("), ")")
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].Field != want || result.Conditions[0].Operator != "exists" {
			t.Errorf("known negative bare field %q was not promoted: %+v", query, result)
		}
	}
	negativeNumber := ExtractConditionsWithOptions(`where(-5)`, options)
	if len(negativeNumber.Errors) != 0 || len(negativeNumber.Conditions) != 1 || negativeNumber.Conditions[0].Field != "" || negativeNumber.Conditions[0].Operator != "keyword" || negativeNumber.Conditions[0].Value != "-5" {
		t.Errorf("negative NUMBER behavior changed: %+v", negativeNumber)
	}
}

func TestPrefixHyphenPreservesTypedNegativeBareOperands(t *testing.T) {
	for _, query := range []string{`where(a==-field)`, `where(a!==-field)`, `where(a==-5mb)`, `where(a>-field)`, `where(a<=-field)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].RHS == nil || result.Conditions[0].RHS.Kind != OperandField {
			t.Errorf("negative bare RHS should remain a field operand for %q: %+v", query, result)
		}
	}
	for _, query := range []string{`where(a!=-field)`, `where(a!=-5mb)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].RHS == nil || result.Conditions[0].RHS.Kind != OperandString {
			t.Errorf("non-key inequality RHS should remain a string for %q: %+v", query, result)
		}
	}
	for _, query := range []string{`where(a>-5mb)`, `where(a==-5)`} {
		result := ExtractConditions(query)
		if len(result.Errors) != 0 || len(result.Conditions) != 1 {
			t.Errorf("negative numeric operand should remain accepted for %q: %+v", query, result)
		}
	}
}

func TestPrefixHyphenKnownNegativeBareRegexPair(t *testing.T) {
	result := ExtractConditionsWithOptions(`where(-5mb /err/i)`, Options{KnownFields: []string{"-5mb"}})
	if len(result.Errors) != 0 || len(result.Conditions) != 1 || result.Conditions[0].Field != "-5mb" || result.Conditions[0].Operator != "=~" || result.Conditions[0].RHS == nil || result.Conditions[0].RHS.Kind != OperandRegex {
		t.Fatalf("known negative bare regex pair was not combined: %+v", result)
	}
}
