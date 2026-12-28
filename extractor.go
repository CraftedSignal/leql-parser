package leql

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/antlr4-go/antlr/v4"
)

// MaxParseTime caps cooperative parsing checks. ANTLR may continue inside a
// prediction between checks; this is not a hard wall-clock or memory bound.
var MaxParseTime = 5 * time.Second

// Condition represents a field condition extracted from a LEQL query
type Condition struct {
	// Loose records that this condition originated inside a WHERE with the
	// trailing loose modifier. It does not define evaluation for every operator.
	Loose           bool     `json:"loose,omitempty"`
	Field           string   `json:"field"`
	Operator        string   `json:"operator"`
	Value           string   `json:"value"`
	RHS             *Operand `json:"rhs,omitempty"` // Typed RHS syntax; nil for bare searches and legacy unknown metadata
	Negated         bool     `json:"negated"`
	CaseInsensitive bool     `json:"case_insensitive,omitempty"`
	RegexFlags      string   `json:"regex_flags,omitempty"` // Accepted regex flags, preserving spelling and order
	PipeStage       int      `json:"pipe_stage"`
	LogicalOp       string   `json:"logical_op"`             // Flat connector to the previous condition; Expression preserves grouping
	Alternatives    []string `json:"alternatives,omitempty"` // For OR conditions on same field
	IsComputed      bool     `json:"is_computed,omitempty"`  // True if field was created by a computed expression
	SourceField     string   `json:"source_field,omitempty"` // Original field before transformation (for computed fields)
}

// BooleanOperator represents a parsed boolean expression operator.
type BooleanOperator string

const (
	BooleanCondition BooleanOperator = "condition"
	BooleanAnd       BooleanOperator = "and"
	BooleanOr        BooleanOperator = "or"
)

// ConditionExpression preserves semantic boolean structure over extracted
// Conditions. ConditionIndex references ParseResult.Conditions.
type ConditionExpression struct {
	Operator       BooleanOperator        `json:"operator"`
	ConditionIndex int                    `json:"condition_index"`
	Children       []*ConditionExpression `json:"children,omitempty"`
}

// HavingPredicate describes a post-aggregation group filter. It is separate
// from Conditions, which describe predicates evaluated against input events.
type HavingPredicate struct {
	Function string   `json:"function"`
	Field    string   `json:"field,omitempty"`
	Operator string   `json:"operator"`
	RHS      *Operand `json:"rhs,omitempty"`
}

// Timeslice describes the authored count or duration of a timeslice clause.
type Timeslice struct {
	Kind  string `json:"kind"` // "count" or "duration"
	Value string `json:"value"`
}

// FromSelection preserves source-selection predicates independently from
// WHERE predicates. Expression condition indexes are local to Conditions.
type FromSelection struct {
	Conditions []Condition          `json:"conditions"`
	Expression *ConditionExpression `json:"expression,omitempty"`
}

// ParseResult contains all conditions extracted from the query
type ParseResult struct {
	// ExpressionIncomplete means FROM/WHERE structure is damaged or syntax
	// damage cannot be confidently assigned to a non-source clause. Conditions remain best-effort; Expression is withheld. This is
	// not a general validity flag: callers must still inspect Errors.
	ExpressionIncomplete      bool               `json:"expression_incomplete,omitempty"`
	AllKeyCardinalityRejected bool               `json:"all_key_cardinality_rejected,omitempty"`
	SyntaxDiagnostics         []SyntaxDiagnostic `json:"syntax_diagnostics,omitempty"`
	// Loose preserves the trailing WHERE modifier; FROM conditions remain strict.
	Loose          bool                 `json:"loose,omitempty"`
	Conditions     []Condition          `json:"conditions"`
	Expression     *ConditionExpression `json:"expression,omitempty"`
	From           *FromSelection       `json:"from,omitempty"`
	GroupByFields  []string             `json:"group_by_fields,omitempty"` // Fields from groupby clause
	ComputedFields map[string]string    `json:"computed_fields,omitempty"` // Map of computed field name -> source field
	Having         *HavingPredicate     `json:"having,omitempty"`          // Post-aggregation predicate
	Timeslice      *Timeslice           `json:"timeslice,omitempty"`
	Projections    []Projection         `json:"projections,omitempty"`
	Sort           []SortSpecification  `json:"sort,omitempty"`
	LimitValues    []string             `json:"limit_values,omitempty"`
	Commands       []string             `json:"commands,omitempty"` // List of commands used in the query (where, groupby, calculate, etc.)
	Joins          []JoinInfo           `json:"joins,omitempty"`    // Extracted join info (LEQL has no joins; kept for API parity)
	Errors         []string             `json:"errors,omitempty"`
}

// FieldProvenance indicates where a field originates relative to a join
type FieldProvenance string

const (
	ProvenanceMain      FieldProvenance = "main"
	ProvenanceJoined    FieldProvenance = "joined"
	ProvenanceJoinKey   FieldProvenance = "join_key"
	ProvenanceAmbiguous FieldProvenance = "ambiguous"
)

// JoinInfo captures the structured decomposition of a JOIN command.
// LEQL does not support joins; this type exists for API parity with KQL/SPL parsers.
type JoinInfo struct {
	Type          string       `json:"type"`
	JoinFields    []string     `json:"join_fields,omitempty"`
	LeftFields    []string     `json:"left_fields,omitempty"`
	RightFields   []string     `json:"right_fields,omitempty"`
	RightTable    string       `json:"right_table,omitempty"`
	Subsearch     *ParseResult `json:"subsearch,omitempty"`
	PipeStage     int          `json:"pipe_stage"`
	ExposedFields []string     `json:"exposed_fields,omitempty"`
}

// conditionExtractor walks the parse tree using the visitor pattern to extract conditions.
type conditionExtractor struct {
	budget             *parseBudget
	knownFields        map[string]struct{}
	lexicalDamage      []sourceSpan
	sourceSyntaxDamage map[antlr.ParserRuleContext]bool
	*BaseLEQLParserVisitor
	conditions                  []Condition
	expression                  *ConditionExpression
	from                        *FromSelection
	expressionIncomplete        bool
	groupByFields               []string
	computedFields              map[string]string
	having                      *HavingPredicate
	timeslice                   *Timeslice
	projections                 []Projection
	sort                        []SortSpecification
	limitValues                 []string
	commands                    []string
	errors                      []string
	allKeyCardinalityRejections int
	currentLogicalOp            string
	negated                     bool
	loose                       bool
}

// errorListener collects parse errors
type errorListener struct {
	*antlr.DefaultErrorListener
	errors                   []string
	syntaxDiagnostics        []SyntaxDiagnostic
	damage                   []sourceSpan
	sourceSyntaxDamage       map[antlr.ParserRuleContext]bool
	unattributedSyntaxDamage bool
	budget                   *parseBudget
}

//go:noinline
func (l *errorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, e antlr.RecognitionException) {
	if l.budget != nil {
		l.budget.step()
		if len(l.errors) >= 32 {
			l.budget.reject("syntax error count")
		}
		if len(msg) > 1024 {
			msg = msg[:1024]
		}
	}
	// Actual lexer failures discard input without producing parser ErrorNodes.
	// Token-boundary diagnostics retain their offending token span too.
	if lexer, ok := recognizer.(*antlr.BaseLexer); ok {
		end := lexer.GetCharIndex() + 1
		if size := lexer.GetInputStream().Size(); end > size {
			end = size
		}
		l.damage = append(l.damage, sourceSpan{start: lexer.TokenStartCharIndex, end: end})
	} else if _, ok := recognizer.(*LEQLLexer); ok {
		if token, ok := offendingSymbol.(antlr.Token); ok {
			l.damage = append(l.damage, sourceSpan{start: token.GetStart(), end: token.GetStop() + 1})
		}
	}
	// Some parser recovery (for example a dangling OR) reports an error
	// without creating an ErrorNode. Record its owning source clause while
	// the parser context is available; a token offset alone could instead
	// attribute a missing delimiter to the following intact clause.
	if parser, ok := recognizer.(antlr.Parser); ok {
		owned := false
		for ctx := parser.GetParserRuleContext(); ctx != nil; {
			l.budget.step()
			switch ctx.(type) {
			case *FromClauseContext, *WhereClauseContext:
				owned = true
				if l.sourceSyntaxDamage == nil {
					l.sourceSyntaxDamage = make(map[antlr.ParserRuleContext]bool)
				}
				if !l.sourceSyntaxDamage[ctx] {
					l.budget.reserveOutput(1)
					l.sourceSyntaxDamage[ctx] = true
				}
				ctx = nil
			case *SelectClauseContext, *GroupbyClauseContext, *CalculateClauseContext, *HavingClauseContext, *SortClauseContext, *LimitClauseContext, *TimesliceClauseContext:
				owned = true
				ctx = nil
			default:
				ctx, _ = ctx.GetParent().(antlr.ParserRuleContext)
			}
		}
		if !owned {
			l.unattributedSyntaxDamage = true
		}
	}
	if kind, ok := syntaxDiagnosticKind(recognizer); ok {
		if l.budget != nil {
			l.budget.reserveOutput(1)
		}
		l.syntaxDiagnostics = append(l.syntaxDiagnostics, SyntaxDiagnostic{
			Kind:    kind,
			Line:    line,
			Column:  column + 1,
			Message: msg,
		})
	}
	l.errors = append(l.errors, msg)
}

func syntaxDiagnosticKind(recognizer antlr.Recognizer) (SyntaxDiagnosticKind, bool) {
	switch recognizer.(type) {
	case *antlr.BaseLexer, *LEQLLexer:
		return SyntaxDiagnosticLexer, true
	case antlr.Parser:
		return SyntaxDiagnosticParser, true
	default:
		return "", false
	}
}

// ExtractConditions parses a LEQL query and extracts all field conditions.
// This is the main entry point for the LEQL parser.
// Bare words such as where(run) are keyword searches (Field "", Operator
// "keyword"), correcting the earlier field-existence interpretation. Regex
// literals after =/!= use =~/!~ and retain RegexFlags. Typed RHS metadata
// distinguishes literals from field references imposed by ==/!==.
// Loose preserves WHERE mode as query and condition metadata. Consumers must
// honor that metadata when evaluating supported loose-mode operations.
func ExtractConditions(query string) *ParseResult {
	return ExtractConditionsContext(context.Background(), query)
}

// ExtractConditionsContext applies caller cancellation and MaxParseTime at
// cooperative boundaries. No parsing goroutine outlives this call.
func ExtractConditionsContext(ctx context.Context, query string) *ParseResult {
	return extractConditionsContext(ctx, query, defaultParseLimits())
}

func extractConditionsContext(ctx context.Context, query string, limits parseLimits) *ParseResult {
	return extractConditionsContextWithOptions(ctx, query, limits, Options{})
}

func extractConditionsContextWithOptions(ctx context.Context, query string, limits parseLimits, options Options) (result *ParseResult) {
	defer func() {
		if value := recover(); value != nil {
			result = &ParseResult{Conditions: []Condition{}, Commands: []string{}, Errors: []string{parseFailure(value).Error()}}
		}
	}()
	budget, cancel := newParseBudget(ctx, limits)
	defer cancel()
	return extractConditionsInternalWithOptions(query, budget, options)
}

func extractConditionsInternalWithOptions(query string, budget *parseBudget, options Options) (result *ParseResult) {
	budget.input(query)
	knownFields, validKnownFields := knownFieldSet(options, budget)
	if !validKnownFields {
		budget.check()
		return &ParseResult{Conditions: []Condition{}, Commands: []string{}, Errors: []string{"known field is not valid UTF-8"}, ExpressionIncomplete: true}
	}
	budget.check()
	if !utf8.ValidString(query) {
		budget.check()
		return &ParseResult{Conditions: []Condition{}, Commands: []string{}, Errors: []string{"query is not valid UTF-8"}, ExpressionIncomplete: true}
	}
	preflight(query, budget, false, nil)
	normalizedQuery := query
	lexerErrors := &errorListener{budget: budget}
	stream := preflight(normalizedQuery, budget, true, lexerErrors)
	parser := NewLEQLParser(&budgetTokenStream{CommonTokenStream: stream, budget: budget})

	// Remove default error listener and add our own
	parser.RemoveErrorListeners()
	parserErrors := &errorListener{budget: budget}
	parser.AddErrorListener(parserErrors)

	// Parse the query
	tree := parser.Query()

	// Walk the tree using visitor to extract conditions
	extractor := &conditionExtractor{
		budget:             budget,
		knownFields:        knownFields,
		lexicalDamage:      lexerErrors.damage,
		sourceSyntaxDamage: parserErrors.sourceSyntaxDamage,
		conditions:         make([]Condition, 0),
		groupByFields:      make([]string, 0),
		computedFields:     make(map[string]string),
		commands:           make([]string, 0),
		currentLogicalOp:   "AND",
	}
	extractor.expressionIncomplete = parserErrors.unattributedSyntaxDamage || extractor.hasUnattributedLexicalDamage(tree)
	extractor.validateImplicitAdjacency(tree)
	extractor.validateRegexLiteralUses(tree)
	extractor.validateVariableScopes(tree, false)
	extractor.visit(tree)
	budget.check()
	extractor.checkOutput()

	// Combine errors
	allErrors := append(lexerErrors.errors, parserErrors.errors...)
	allErrors = append(allErrors, extractor.errors...)
	extractor.synchronizeLogicalOps()
	if extractor.expressionIncomplete {
		extractor.expression = nil
	}

	budget.outputSize(len(extractor.conditions))
	budget.check()

	return &ParseResult{
		Loose:                     extractor.loose,
		Conditions:                extractor.conditions,
		Expression:                extractor.expression,
		From:                      extractor.from,
		ExpressionIncomplete:      extractor.expressionIncomplete,
		AllKeyCardinalityRejected: extractor.allKeyCardinalityRejections > 0,
		SyntaxDiagnostics:         mergeSyntaxDiagnostics(lexerErrors.syntaxDiagnostics, parserErrors.syntaxDiagnostics, budget),
		GroupByFields:             extractor.groupByFields,
		ComputedFields:            extractor.computedFields,
		Having:                    extractor.having,
		Timeslice:                 extractor.timeslice,
		Projections:               extractor.projections,
		Sort:                      extractor.sort,
		LimitValues:               extractor.limitValues,
		Commands:                  extractor.commands,
		Joins:                     nil,
		Errors:                    allErrors,
	}
}

// visit dispatches to the appropriate visitor method based on the node type.
func (e *conditionExtractor) visit(tree antlr.ParseTree) {
	e.budget.step()
	e.checkOutput()
	if tree == nil {
		return
	}
	switch ctx := tree.(type) {
	case *QueryContext:
		e.visitQuery(ctx)
	case *FromClauseContext:
		e.visitFromClause(ctx)
	case *WhereClauseContext:
		e.visitWhereClause(ctx)
	case *GroupbyClauseContext:
		e.visitGroupbyClause(ctx)
	case *CalculateClauseContext:
		e.visitCalculateClause(ctx)
	case *SelectClauseContext:
		e.visitSelectClause(ctx)
	case *SortClauseContext:
		e.visitSortClause(ctx)
	case *LimitClauseContext:
		e.visitLimitClause(ctx)
	case *TimesliceClauseContext:
		e.visitTimesliceClause(ctx)
	case *HavingClauseContext:
		e.visitHavingClause(ctx)
	// Boolean expression nodes
	case *AndExprContext:
		e.visitAndExpr(ctx)
	case *ImplicitAndExprContext:
		e.visitImplicitAndExpr(ctx)
	case *OrExprContext:
		e.visitOrExpr(ctx)
	case *NotExprContext:
		e.visitNotExpr(ctx)
	case *PrefixHyphenExprContext:
		e.visitPrefixHyphenExpr(ctx)
	case *ParenExprContext:
		e.visitParenExpr(ctx)
	case *NestedWhereExprContext:
		e.visitNestedWhereExpr(ctx)
	case *ConditionExprContext:
		e.visitConditionExpr(ctx)
	case *KeywordExprContext:
		e.visitKeywordExpr(ctx)
	case *RegexExprContext:
		e.visitRegexExpr(ctx)
	// Condition nodes
	case *ComparisonConditionContext:
		e.visitComparisonCondition(ctx)
	case *RegexMatchConditionContext:
		e.visitRegexMatchCondition(ctx)
	case *StringConditionContext:
		e.visitStringCondition(ctx)
	case *SetConditionContext:
		e.visitSetCondition(ctx)
	case *ListStringConditionContext:
		e.visitListStringCondition(ctx)
	case *NotEqualListConditionContext:
		e.visitNotEqualListCondition(ctx)
	case *NegatedComparisonConditionContext:
		e.visitNegatedComparisonCondition(ctx)
	case *NegatedRegexMatchConditionContext:
		e.visitNegatedRegexMatchCondition(ctx)
	case *NegatedStringConditionContext:
		e.visitNegatedStringCondition(ctx)
	case *NegatedSetConditionContext:
		e.visitNegatedSetCondition(ctx)
	case *NegatedListStringConditionContext:
		e.visitNegatedListStringCondition(ctx)
	case *PostfixNegatedComparisonConditionContext:
		e.visitPostfixNegatedComparisonCondition(ctx)
	case *PostfixNegatedRegexMatchConditionContext:
		e.visitPostfixNegatedRegexMatchCondition(ctx)
	case *PostfixNegatedStringConditionContext:
		e.visitPostfixNegatedStringCondition(ctx)
	case *PostfixNegatedSetConditionContext:
		e.visitPostfixNegatedSetCondition(ctx)
	case *PostfixNegatedListStringConditionContext:
		e.visitPostfixNegatedListStringCondition(ctx)
	case *NocaseConditionContext:
		e.visitNocaseCondition(ctx)
	case *IpConditionContext:
		e.visitIpCondition(ctx)
	case *IpSetConditionContext:
		e.visitIpSetCondition(ctx)
	case *AllFieldsComparisonConditionContext:
		e.visitAllFieldsComparisonCondition(ctx)
	case *AllFieldsIpConditionContext:
		e.visitAllFieldsIpCondition(ctx)
	case *AllFieldsSetConditionContext:
		e.visitAllFieldsSetCondition(ctx)
	case *AllFieldsStringConditionContext:
		e.visitAllFieldsStringCondition(ctx)
	case *AllFieldsListStringConditionContext:
		e.visitAllFieldsListStringCondition(ctx)
	case *AllFieldsNocaseConditionContext:
		e.visitAllFieldsNocaseCondition(ctx)
	case *FieldExistsConditionContext:
		e.visitFieldExistsCondition(ctx)
	case *NumberKeywordConditionContext:
		e.visitNumberKeywordCondition(ctx)
	case *VariableConditionContext:
		e.visitVariableCondition(ctx)
	default:
		// For unknown nodes, visit children
		if node, ok := tree.(antlr.RuleNode); ok {
			for i := 0; i < node.GetChildCount(); i++ {
				child := node.GetChild(i)
				if pt, ok := child.(antlr.ParseTree); ok {
					e.visit(pt)
				}
			}
		}
	}
}

// visitQuery processes the top-level query rule.
func (e *conditionExtractor) visitQuery(ctx *QueryContext) {
	if ctx.FromClause() != nil {
		e.visit(ctx.FromClause().(antlr.ParseTree))
	}
	if ctx.SelectClause() != nil {
		e.visit(ctx.SelectClause().(antlr.ParseTree))
	}
	if ctx.WhereClause() != nil {
		e.visit(ctx.WhereClause().(antlr.ParseTree))
	}
	if ctx.GroupbyClause() != nil {
		e.visit(ctx.GroupbyClause().(antlr.ParseTree))
	}
	if ctx.CalculateClause() != nil {
		e.visit(ctx.CalculateClause().(antlr.ParseTree))
	}
	if ctx.HavingClause() != nil {
		e.visit(ctx.HavingClause().(antlr.ParseTree))
	}
	if ctx.SortClause() != nil {
		e.visit(ctx.SortClause().(antlr.ParseTree))
	}
	if ctx.LimitClause() != nil {
		e.visit(ctx.LimitClause().(antlr.ParseTree))
	}
	if ctx.TimesliceClause() != nil {
		e.visit(ctx.TimesliceClause().(antlr.ParseTree))
	}
}

// visitFromClause handles the from(...) clause (log source selection).
func (e *conditionExtractor) visitFromClause(ctx *FromClauseContext) {
	e.commands = append(e.commands, "from")
	intact := !e.sourceSyntaxDamage[ctx] && e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN())
	if !intact {
		e.expressionIncomplete = true
	}
	if ctx.Expression() != nil {
		start := len(e.conditions)
		rejectedBefore := e.allKeyCardinalityRejections
		expression := e.buildExpression(ctx.Expression().(antlr.ParseTree))
		clauseRejected := e.allKeyCardinalityRejections > rejectedBefore
		e.mergeClauseExpression(expression)
		if intact && len(e.conditions) > start && (expression != nil || clauseRejected) {
			e.budget.reserveOutput(1)
			e.from = &FromSelection{
				Conditions: cloneSemanticConditions(e.conditions[start:], e.budget),
			}
			if expression != nil && !clauseRejected {
				e.from.Expression = cloneConditionExpressionOffset(expression, -start, e.budget)
			}
		}
	}
}

// visitWhereClause handles the where(...) clause.
func (e *conditionExtractor) visitWhereClause(ctx *WhereClauseContext) {
	e.commands = append(e.commands, "where")
	if e.sourceSyntaxDamage[ctx] || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		e.expressionIncomplete = true
	}
	e.loose = ctx.LOOSE() != nil
	start := len(e.conditions)
	if ctx.Expression() != nil {
		e.mergeClauseExpression(e.buildExpression(ctx.Expression().(antlr.ParseTree)))
	}
	for i := start; i < len(e.conditions); i++ {
		e.budget.step()
		e.conditions[i].Loose = e.loose
	}
}

func (e *conditionExtractor) mergeClauseExpression(expression *ConditionExpression) {
	e.expression = combineExpressions(BooleanAnd, e.expression, expression)
}

// visitGroupbyClause handles the groupby(...) clause.
func (e *conditionExtractor) visitGroupbyClause(ctx *GroupbyClauseContext) {
	e.commands = append(e.commands, "groupby")
	if ctx == nil || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		return
	}
	fields := ctx.AllFieldName()
	if len(fields) > 5 {
		e.errors = append(e.errors, "groupby supports at most 5 fields")
	}
	for _, fn := range fields {
		e.groupByFields = append(e.groupByFields, stripQuotes(fn.GetText()))
	}
}

// visitCalculateClause handles the calculate(...) clause.
//
//go:noinline
func (e *conditionExtractor) visitCalculateClause(ctx *CalculateClauseContext) {
	e.commands = append(e.commands, "calculate")
	if ctx == nil || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		return
	}
	if expr := leqlCalculateExpression(ctx); expr != "" {
		e.computedFields["calculate"] = expr
	}
}

func leqlCalculateExpression(ctx *CalculateClauseContext) string {
	if ctx == nil || ctx.CalcExpr() == nil {
		return ""
	}
	expr := ctx.CalcExpr()
	if withField := expr.CalcFunctionWithField(); withField != nil {
		function := leqlCalcFunctionWithFieldName(withField)
		if function == "" || withField.FieldName() == nil {
			return ""
		}
		return function + "(" + stripQuotes(withField.FieldName().GetText()) + ")"
	}
	if fn := expr.CalcFunction(); fn != nil {
		if fn.COUNT() != nil {
			return "count()"
		}
		if fn.BYTES() != nil {
			return "bytes()"
		}
	}
	if percentile := expr.PercentileFunction(); percentile != nil && percentile.NUMBER() != nil {
		// Keep the authored decimal/exponent rather than rounding through a float.
		argument := percentile.NUMBER().GetText()
		if field := percentile.FieldName(); field != nil {
			return "percentile(" + stripQuotes(field.GetText()) + "," + argument + ")"
		}
		return "percentile(" + argument + ")"
	}
	return ""
}

func leqlCalcFunctionWithFieldName(ctx ICalcFunctionWithFieldContext) string {
	switch {
	case ctx.SUM() != nil:
		return "sum"
	case ctx.AVERAGE() != nil:
		return "avg"
	case ctx.UNIQUE() != nil:
		return "distinct_count"
	case ctx.MIN() != nil:
		return "min"
	case ctx.MAX() != nil:
		return "max"
	case ctx.COUNT() != nil:
		return "count"
	case ctx.BYTES() != nil:
		return "bytes"
	case ctx.STANDARDDEVIATION() != nil || ctx.SD() != nil:
		return "stddev"
	default:
		return ""
	}
}

// visitTimesliceClause handles the timeslice(...) clause.
//
//go:noinline
func (e *conditionExtractor) visitTimesliceClause(ctx *TimesliceClauseContext) {
	e.commands = append(e.commands, "timeslice")
	if ctx == nil || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		return
	}
	token, kind := ctx.NUMBER(), "count"
	if token == nil {
		token, kind = ctx.TIME_UNIT(), "duration"
	}
	if token == nil || token.GetSymbol().GetTokenIndex() < 0 {
		return
	}
	value := token.GetText()
	e.budget.reserveOutput(1)
	e.timeslice = &Timeslice{Kind: kind, Value: value}
	if kind == "count" && !validTimesliceCount(value, e.budget) {
		e.errors = append(e.errors, "timeslice count must be a whole number between 1 and 200")
	}
}

// visitHavingClause handles the having(...) clause.
//
//go:noinline
func (e *conditionExtractor) visitHavingClause(ctx *HavingClauseContext) {
	e.commands = append(e.commands, "having")
	if ctx == nil || ctx.HavingCondition() == nil || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		return
	}
	condition := ctx.HavingCondition()
	if condition.ComparisonOp() == nil || condition.Value() == nil {
		return
	}
	operator := condition.ComparisonOp().GetText()
	switch operator {
	case "=", "!=", "==", "!==", ">", ">=", "<", "<=":
	default:
		return // ANTLR may recover a missing operator as an empty context.
	}
	if condition.Value().GetText() == "" {
		return // A quoted empty string has source text; a missing value does not.
	}
	function, field := "", ""
	if percentile := condition.HavingPercentileFunction(); percentile != nil {
		if percentile.NUMBER() == nil || percentile.FieldName() == nil {
			return
		}
		function = "percentile(" + percentile.NUMBER().GetText() + ")"
		field = stripQuotes(percentile.FieldName().GetText())
		query, ok := ctx.GetParent().(*QueryContext)
		if !ok || !e.hasCalculateField(query.CalculateClause()) {
			e.budget.reserveOutput(1)
			e.errors = append(e.errors, "having field calculation requires calculate(function:key)")
			return
		}
	} else if withField := condition.CalcFunctionWithField(); withField != nil {
		if withField.FieldName() == nil {
			return
		}
		query, ok := ctx.GetParent().(*QueryContext)
		if !ok || !e.hasCalculateField(query.CalculateClause()) {
			e.budget.reserveOutput(1)
			e.errors = append(e.errors, "having field calculation requires calculate(function:key)")
			return
		}
		function = leqlCalcFunctionWithFieldName(withField)
		field = stripQuotes(withField.FieldName().GetText())
	} else if simple := condition.CalcFunction(); simple != nil {
		function = strings.ToLower(simple.GetText())
	}
	if function == "" {
		return
	}
	e.budget.reserveOutput(2)
	rhs := scalarOperand(condition.Value(), e.budget)
	e.having = &HavingPredicate{Function: function, Field: field, Operator: operator, RHS: &rhs}
}

func (e *conditionExtractor) hasCalculateField(ctx ICalculateClauseContext) bool {
	e.budget.step()
	if ctx == nil || e.computedFields["calculate"] == "" || ctx.CalcExpr() == nil {
		return false
	}
	if withField := ctx.CalcExpr().CalcFunctionWithField(); withField != nil {
		return withField.FieldName() != nil
	}
	if percentile := ctx.CalcExpr().PercentileFunction(); percentile != nil {
		return percentile.FieldName() != nil
	}
	return false
}

// Recovery nodes can otherwise be mistaken for authored field or value text.
// Inspect only the relevant clause so unrelated syntax errors do not hide it.
func (e *conditionExtractor) hasRecoveryNode(tree antlr.Tree) bool {
	stack := []antlr.Tree{tree}
	for len(stack) > 0 {
		e.budget.step()
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, ok := node.(antlr.ErrorNode); ok {
			return true
		}
		stack = append(stack, node.GetChildren()...)
	}
	return false
}

// --- Boolean expression visitors ---

func (e *conditionExtractor) visitAndExpr(ctx *AndExprContext) {
	exprs := ctx.AllExpression()
	if len(exprs) >= 1 {
		e.visit(exprs[0].(antlr.ParseTree))
	}
	e.currentLogicalOp = "AND"
	if len(exprs) >= 2 {
		e.visit(exprs[1].(antlr.ParseTree))
	}
}

func (e *conditionExtractor) visitImplicitAndExpr(ctx *ImplicitAndExprContext) {
	exprs := ctx.AllExpression()
	if _, ok := e.knownFieldRegexExpression(exprs); ok {
		return
	}
	if len(exprs) >= 1 {
		e.visit(exprs[0].(antlr.ParseTree))
	}
	e.currentLogicalOp = "AND"
	if len(exprs) >= 2 {
		e.visit(exprs[1].(antlr.ParseTree))
	}
}

func (e *conditionExtractor) visitOrExpr(ctx *OrExprContext) {
	exprs := ctx.AllExpression()
	if len(exprs) >= 1 {
		e.visit(exprs[0].(antlr.ParseTree))
	}
	e.currentLogicalOp = "OR"
	if len(exprs) >= 2 {
		e.visit(exprs[1].(antlr.ParseTree))
	}
}

func (e *conditionExtractor) visitNotExpr(ctx *NotExprContext) {
	prevNegated := e.negated
	e.negated = !e.negated
	if ctx.Expression() != nil {
		e.visit(ctx.Expression().(antlr.ParseTree))
	}
	e.negated = prevNegated
}

func (e *conditionExtractor) visitPrefixHyphenExpr(ctx *PrefixHyphenExprContext) {
	prevNegated := e.negated
	e.negated = !e.negated
	if ctx.Expression() != nil {
		e.visit(ctx.Expression().(antlr.ParseTree))
	}
	e.negated = prevNegated
}

func (e *conditionExtractor) buildExpression(tree antlr.ParseTree) *ConditionExpression {
	if tree == nil {
		return nil
	}

	switch ctx := tree.(type) {
	case *AndExprContext:
		return e.buildBinaryExpression(ctx.AllExpression(), BooleanAnd)
	case *ImplicitAndExprContext:
		exprs := ctx.AllExpression()
		if expression, ok := e.knownFieldRegexExpression(exprs); ok {
			return expression
		}
		return e.buildBinaryExpression(exprs, BooleanAnd)
	case *OrExprContext:
		return e.buildBinaryExpression(ctx.AllExpression(), BooleanOr)
	case *NotExprContext:
		prevNegated := e.negated
		e.negated = !e.negated
		var child *ConditionExpression
		if ctx.Expression() != nil {
			child = e.buildExpression(ctx.Expression().(antlr.ParseTree))
		}
		e.negated = prevNegated
		return invertExpression(child)
	case *PrefixHyphenExprContext:
		if ctx.Expression() != nil {
			prevNegated := e.negated
			e.negated = !e.negated
			child := e.buildExpression(ctx.Expression().(antlr.ParseTree))
			e.negated = prevNegated
			return invertExpression(child)
		}
	case *ParenExprContext:
		if ctx.Expression() != nil {
			return e.buildExpression(ctx.Expression().(antlr.ParseTree))
		}
	case *NestedWhereExprContext:
		if ctx.Expression() != nil {
			return e.buildExpression(ctx.Expression().(antlr.ParseTree))
		}
	case *ConditionExprContext:
		if ctx.Condition() != nil {
			return e.buildLeafExpression(ctx.Condition().(antlr.ParseTree))
		}
	case *KeywordExprContext, *RegexExprContext:
		return e.buildLeafExpression(ctx)
	}

	return e.buildLeafExpression(tree)
}

func (e *conditionExtractor) buildBinaryExpression(exprs []IExpressionContext, operator BooleanOperator) *ConditionExpression {
	if len(exprs) == 0 {
		return nil
	}
	left := e.buildExpression(exprs[0].(antlr.ParseTree))
	if len(exprs) == 1 {
		return left
	}
	previousLogicalOp := e.currentLogicalOp
	if operator == BooleanOr {
		e.currentLogicalOp = "OR"
	} else {
		e.currentLogicalOp = "AND"
	}
	right := e.buildExpression(exprs[1].(antlr.ParseTree))
	e.currentLogicalOp = previousLogicalOp
	return combineExpressions(operator, left, right)
}

func (e *conditionExtractor) buildLeafExpression(tree antlr.ParseTree) *ConditionExpression {
	start := len(e.conditions)
	e.visit(tree)
	return e.conditionRangeExpression(start, len(e.conditions))
}

func (e *conditionExtractor) conditionRangeExpression(start, end int) *ConditionExpression {
	if start < 0 || end <= start || end > len(e.conditions) {
		return nil
	}

	expression := conditionIndexExpression(start)
	for index := start + 1; index < end; index++ {
		operator := BooleanAnd
		if strings.EqualFold(e.conditions[index].LogicalOp, "OR") {
			operator = BooleanOr
		}
		expression = combineExpressions(operator, expression, conditionIndexExpression(index))
	}
	return expression
}

func conditionIndexExpression(index int) *ConditionExpression {
	return &ConditionExpression{Operator: BooleanCondition, ConditionIndex: index}
}

func cloneConditionExpressionOffset(expression *ConditionExpression, offset int, budget *parseBudget) *ConditionExpression {
	budget.step()
	if expression == nil {
		return nil
	}
	budget.reserveOutput(1)
	clone := &ConditionExpression{Operator: expression.Operator, ConditionIndex: expression.ConditionIndex + offset}
	if len(expression.Children) > 0 {
		budget.reserveOutput(len(expression.Children))
		clone.Children = make([]*ConditionExpression, 0, len(expression.Children))
		for _, child := range expression.Children {
			clone.Children = append(clone.Children, cloneConditionExpressionOffset(child, offset, budget))
		}
	}
	return clone
}

// synchronizeLogicalOps makes the legacy flat condition projection agree with
// the effective connective between adjacent leaves in Expression. Expression
// remains the source of truth for nested grouping, which LogicalOp cannot
// represent by itself.
func (e *conditionExtractor) synchronizeLogicalOps() {
	synchronizeConditionLogicalOps(e.conditions, e.expression, e.budget)
	if e.from != nil {
		synchronizeConditionLogicalOps(e.from.Conditions, e.from.Expression, e.budget)
	}
}

func synchronizeConditionLogicalOps(conditions []Condition, expression *ConditionExpression, budget *parseBudget) {
	if expression == nil || len(conditions) == 0 {
		return
	}
	type frame struct {
		expression *ConditionExpression
		incoming   string
	}
	// Charge work for the temporary connector projection and initial traversal
	// frame before allocating them. This is temporary memory, not returned output;
	// additional stack entries are charged before each append below.
	for range conditions {
		budget.step()
	}
	budget.step()
	connectors := make([]string, len(conditions))
	stack := []frame{{expression: expression, incoming: "AND"}}
	valid := true
	nextCondition := 0
	for len(stack) > 0 {
		budget.step()
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current.expression == nil {
			valid = false
			continue
		}
		switch current.expression.Operator {
		case BooleanCondition:
			index := current.expression.ConditionIndex
			if len(current.expression.Children) != 0 || index != nextCondition || index >= len(conditions) {
				valid = false
				continue
			}
			switch current.incoming {
			case "AND", string(BooleanAnd):
				connectors[index] = "AND"
			case "OR", string(BooleanOr):
				connectors[index] = "OR"
			default:
				valid = false
				continue
			}
			nextCondition++
		case BooleanAnd, BooleanOr:
			children := current.expression.Children
			if len(children) < 2 {
				valid = false
				continue
			}
			for index := len(children) - 1; index >= 0; index-- {
				budget.step()
				incoming := current.incoming
				if index > 0 {
					incoming = string(current.expression.Operator)
				}
				stack = append(stack, frame{expression: children[index], incoming: incoming})
			}
		default:
			valid = false
		}
	}
	if !valid {
		return
	}
	if nextCondition != len(conditions) {
		return
	}
	// Charge the complete mutation pass before changing any public condition.
	// If work/cancellation limits abort, the existing projection remains intact.
	for range conditions {
		budget.step()
	}
	for index := range conditions {
		conditions[index].LogicalOp = connectors[index]
	}
}

func combineExpressions(operator BooleanOperator, left, right *ConditionExpression) *ConditionExpression {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}

	expression := &ConditionExpression{Operator: operator}
	if left.Operator == operator {
		expression.Children = append(expression.Children, left.Children...)
	} else {
		expression.Children = append(expression.Children, left)
	}
	if right.Operator == operator {
		expression.Children = append(expression.Children, right.Children...)
	} else {
		expression.Children = append(expression.Children, right)
	}
	return expression
}

func invertExpression(expression *ConditionExpression) *ConditionExpression {
	if expression == nil {
		return nil
	}

	switch expression.Operator {
	case BooleanAnd:
		return invertExpressionChildren(BooleanOr, expression.Children)
	case BooleanOr:
		return invertExpressionChildren(BooleanAnd, expression.Children)
	default:
		return expression
	}
}

func invertExpressionChildren(operator BooleanOperator, children []*ConditionExpression) *ConditionExpression {
	inverted := &ConditionExpression{Operator: operator}
	for _, child := range children {
		if converted := invertExpression(child); converted != nil {
			inverted.Children = append(inverted.Children, converted)
		}
	}
	if len(inverted.Children) == 1 {
		return inverted.Children[0]
	}
	return inverted
}

func (e *conditionExtractor) visitParenExpr(ctx *ParenExprContext) {
	if ctx.Expression() != nil {
		e.visit(ctx.Expression().(antlr.ParseTree))
	}
}

func (e *conditionExtractor) visitNestedWhereExpr(ctx *NestedWhereExprContext) {
	if ctx.Expression() != nil {
		e.visit(ctx.Expression().(antlr.ParseTree))
	}
}

func (e *conditionExtractor) visitConditionExpr(ctx *ConditionExprContext) {
	if ctx.Condition() != nil {
		e.visit(ctx.Condition().(antlr.ParseTree))
	}
}

func (e *conditionExtractor) visitKeywordExpr(ctx *KeywordExprContext) {
	if ctx.KeywordSearch() != nil {
		ks := ctx.KeywordSearch()
		switch kw := ks.(type) {
		case *QuotedKeywordContext:
			e.visitQuotedKeyword(kw)
		case *SingleQuotedKeywordContext:
			e.visitSingleQuotedKeyword(kw)
		case *TripleDoubleQuotedKeywordContext:
			e.addCondition("", "keyword", stripTripleQuotes(kw.TRIPLE_DOUBLE_STRING().GetText()))
		case *TripleSingleQuotedKeywordContext:
			e.addCondition("", "keyword", stripTripleQuotes(kw.TRIPLE_SINGLE_STRING().GetText()))
		case *EscapedKeywordContext:
			e.addCondition("", "keyword", decodeEscapedBareValue(kw.GetText(), e.budget))
		case *NegativeBareKeywordContext:
			name := kw.GetText()
			if e.isKnownField(name) {
				e.addCondition(name, "exists", "")
			} else {
				e.addCondition("", "keyword", name)
			}
		case *LeadingHyphenKeywordContext:
			e.addCondition("", "keyword", kw.GetText())
		}
	}
}

func (e *conditionExtractor) visitRegexExpr(ctx *RegexExprContext) {
	if ctx.RegexSearch() != nil {
		rs := ctx.RegexSearch()
		if rp, ok := rs.(*RegexPatternContext); ok {
			e.visitRegexPattern(rp)
		}
	}
}

// --- Keyword and regex search visitors ---

func (e *conditionExtractor) visitQuotedKeyword(ctx *QuotedKeywordContext) {
	text := ctx.DOUBLE_STRING().GetText()
	e.addCondition("", "keyword", stripQuotes(text))
}

//go:noinline
func (e *conditionExtractor) visitSingleQuotedKeyword(ctx *SingleQuotedKeywordContext) {
	text := ctx.SINGLE_STRING().GetText()
	e.addCondition("", "keyword", stripQuotes(text))
}

func (e *conditionExtractor) visitRegexPattern(ctx *RegexPatternContext) {
	text := ctx.REGEX().GetText()
	flags := regexLiteralFlags(text)
	e.appendCondition(Condition{
		Operator:        "regex",
		Value:           stripRegexSlashes(text),
		RegexFlags:      flags,
		CaseInsensitive: strings.Contains(flags, "i"),
		Negated:         e.negated,
		LogicalOp:       e.currentLogicalOp,
	})
	e.currentLogicalOp = "AND"
}

// --- Condition visitors ---

func (e *conditionExtractor) visitComparisonCondition(ctx *ComparisonConditionContext) {
	if ctx.FieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.Value() == nil {
		return
	}
	operator, negated := predicateComparison(ctx, e.negated)
	e.addFieldValueConditions(extractFieldNames(ctx.FieldList()), operator, ctx.Value(), negated, "OR")
}

func (e *conditionExtractor) visitRegexMatchCondition(ctx *RegexMatchConditionContext) {
	if ctx.FieldList() == nil || ctx.RegexMatchOp() == nil || ctx.Value() == nil {
		return
	}
	e.addFieldValueConditions(extractFieldNames(ctx.FieldList()), ctx.RegexMatchOp().GetText(), ctx.Value(), e.negated, "OR")
}

func (e *conditionExtractor) visitNegatedRegexMatchCondition(ctx *NegatedRegexMatchConditionContext) {
	if ctx.FieldList() == nil || ctx.RegexMatchOp() == nil || ctx.Value() == nil {
		return
	}
	e.addFieldValueConditions(extractFieldNames(ctx.FieldList()), ctx.RegexMatchOp().GetText(), ctx.Value(), !e.negated, "OR")
}

func (e *conditionExtractor) visitPostfixNegatedRegexMatchCondition(ctx *PostfixNegatedRegexMatchConditionContext) {
	if ctx.FieldList() == nil || ctx.RegexMatchOp() == nil || ctx.Value() == nil {
		return
	}
	e.addFieldValueConditions(extractFieldNames(ctx.FieldList()), ctx.RegexMatchOp().GetText(), ctx.Value(), !e.negated, "OR")
}

func (e *conditionExtractor) visitStringCondition(ctx *StringConditionContext) {
	if ctx.FieldList() == nil || ctx.StringOp() == nil || ctx.Value() == nil {
		return
	}
	operator := extractStringOp(ctx.StringOp())
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, valueOperand(ctx.Value(), operator, e.budget), e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitSetCondition(ctx *SetConditionContext) {
	if ctx.FieldList() == nil || ctx.SetOp() == nil || ctx.ValueList() == nil {
		return
	}
	operator := cidrSetOperator(extractSetOp(ctx.SetOp()), ctx.ValueList())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitListStringCondition(ctx *ListStringConditionContext) {
	if ctx.FieldList() == nil || ctx.ListStringOp() == nil || ctx.ValueList() == nil {
		return
	}
	operator := extractListStringOp(ctx.ListStringOp())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitNegatedComparisonCondition(ctx *NegatedComparisonConditionContext) {
	if ctx.FieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.Value() == nil {
		return
	}
	operator, negated := predicateComparison(ctx, !e.negated)
	e.addFieldValueConditions(extractFieldNames(ctx.FieldList()), operator, ctx.Value(), negated, "OR")
}

func (e *conditionExtractor) visitNegatedStringCondition(ctx *NegatedStringConditionContext) {
	if ctx.FieldList() == nil || ctx.StringOp() == nil || ctx.Value() == nil {
		return
	}
	operator := extractStringOp(ctx.StringOp())
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, valueOperand(ctx.Value(), operator, e.budget), !e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitNegatedSetCondition(ctx *NegatedSetConditionContext) {
	if ctx.FieldList() == nil || ctx.SetOp() == nil || ctx.ValueList() == nil {
		return
	}
	operator := cidrSetOperator(extractSetOp(ctx.SetOp()), ctx.ValueList())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, !e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitNegatedListStringCondition(ctx *NegatedListStringConditionContext) {
	if ctx.FieldList() == nil || ctx.ListStringOp() == nil || ctx.ValueList() == nil {
		return
	}
	operator := extractListStringOp(ctx.ListStringOp())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, !e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

// Postfix negation: field NOT op value (e.g., field NOT IN [...])

func (e *conditionExtractor) visitPostfixNegatedComparisonCondition(ctx *PostfixNegatedComparisonConditionContext) {
	if ctx.FieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.Value() == nil {
		return
	}
	operator, negated := predicateComparison(ctx, !e.negated)
	e.addFieldValueConditions(extractFieldNames(ctx.FieldList()), operator, ctx.Value(), negated, "OR")
}

func (e *conditionExtractor) visitPostfixNegatedStringCondition(ctx *PostfixNegatedStringConditionContext) {
	if ctx.FieldList() == nil || ctx.StringOp() == nil || ctx.Value() == nil {
		return
	}
	operator := extractStringOp(ctx.StringOp())
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, valueOperand(ctx.Value(), operator, e.budget), !e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitPostfixNegatedSetCondition(ctx *PostfixNegatedSetConditionContext) {
	if ctx.FieldList() == nil || ctx.SetOp() == nil || ctx.ValueList() == nil {
		return
	}
	operator := cidrSetOperator(extractSetOp(ctx.SetOp()), ctx.ValueList())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, !e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitPostfixNegatedListStringCondition(ctx *PostfixNegatedListStringConditionContext) {
	if ctx.FieldList() == nil || ctx.ListStringOp() == nil || ctx.ValueList() == nil {
		return
	}
	operator := extractListStringOp(ctx.ListStringOp())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, !e.negated, "OR", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitNocaseCondition(ctx *NocaseConditionContext) {
	if ctx.FieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.NocaseValue() == nil {
		return
	}
	operator, negated := predicateComparison(ctx, e.negated)
	rhs := valueOperand(ctx.NocaseValue().Value(), "", e.budget)
	rhs.Wrapper = OperandNoCase
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, negated, "OR", !isKeyComparison(operator), "")
}

func (e *conditionExtractor) visitIpCondition(ctx *IpConditionContext) {
	if ctx.FieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.IpValue() == nil {
		return
	}
	operator, negated := predicateComparison(ctx, e.negated)
	e.addIPConditions(extractFieldNames(ctx.FieldList()), operator, ctx.IpValue(), negated, "OR")
}

func (e *conditionExtractor) visitAllFieldsIpCondition(ctx *AllFieldsIpConditionContext) {
	if ctx.AllFieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.IpValue() == nil {
		return
	}
	fields, ok := e.allFieldNamesForCondition(ctx, ctx.AllFieldList())
	if !ok {
		return
	}
	operator, negated := predicateComparison(ctx, e.negated)
	e.addIPConditions(fields, operator, ctx.IpValue(), negated, "AND")
}

func (e *conditionExtractor) addIPConditions(fields []string, operator string, value IIpValueContext, negated bool, fieldLogicalOp string) {
	e.budget.reserveOutput(1)
	operand := ipOperand(value, e.budget)
	rhs := &operand
	switch operator {
	case "=":
		operator = "cidr"
	case "!=":
		operator = "cidr"
		negated = !negated
	default:
		if !isKeyComparison(operator) {
			e.budget.reserveOutput(1)
			e.errors = append(e.errors, "unsupported IP comparison operator: "+operator)
		}
	}
	e.addOperandConditions(fields, operator, rhs, negated, fieldLogicalOp, false, "")
}

func (e *conditionExtractor) visitIpSetCondition(ctx *IpSetConditionContext) {
	if ctx.FieldList() == nil || ctx.ValueList() == nil {
		return
	}
	operator := "cidr"
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, e.negated, "OR", false, "")
}

// visitNotEqualListCondition handles Rapid7's key != ["aaa", "bbb"] exclusion,
// which matches as NOT key IN ["aaa", "bbb"].
func (e *conditionExtractor) visitNotEqualListCondition(ctx *NotEqualListConditionContext) {
	if ctx.FieldList() == nil || ctx.ValueList() == nil {
		return
	}
	operator := "in"
	rhs := listOperand(ctx.ValueList(), e.budget)
	if valueListItemsAllIP(ctx.ValueList()) {
		operator = "cidr"
	}
	e.addOperandConditions(extractFieldNames(ctx.FieldList()), operator, rhs, !e.negated, "OR", false, "")
}

func (e *conditionExtractor) visitAllFieldsComparisonCondition(ctx *AllFieldsComparisonConditionContext) {
	if ctx.AllFieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.Value() == nil {
		return
	}
	fields, ok := e.allFieldNamesForCondition(ctx, ctx.AllFieldList())
	if !ok {
		return
	}
	operator, negated := predicateComparison(ctx, e.negated)
	e.addFieldValueConditions(fields, operator, ctx.Value(), negated, "AND")
}

func (e *conditionExtractor) visitAllFieldsSetCondition(ctx *AllFieldsSetConditionContext) {
	if ctx.AllFieldList() == nil || ctx.SetOp() == nil || ctx.ValueList() == nil {
		return
	}
	fields, ok := e.allFieldNamesForCondition(ctx, ctx.AllFieldList())
	if !ok {
		return
	}
	operator := cidrSetOperator(extractSetOp(ctx.SetOp()), ctx.ValueList())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(fields, operator, rhs, e.negated, "AND", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitAllFieldsStringCondition(ctx *AllFieldsStringConditionContext) {
	if ctx.AllFieldList() == nil || ctx.StringOp() == nil || ctx.Value() == nil {
		return
	}
	fields, ok := e.allFieldNamesForCondition(ctx, ctx.AllFieldList())
	if !ok {
		return
	}
	operator := extractStringOp(ctx.StringOp())
	e.addOperandConditions(fields, operator, valueOperand(ctx.Value(), operator, e.budget), e.negated, "AND", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitAllFieldsListStringCondition(ctx *AllFieldsListStringConditionContext) {
	if ctx.AllFieldList() == nil || ctx.ListStringOp() == nil || ctx.ValueList() == nil {
		return
	}
	fields, ok := e.allFieldNamesForCondition(ctx, ctx.AllFieldList())
	if !ok {
		return
	}
	operator := extractListStringOp(ctx.ListStringOp())
	rhs := listOperand(ctx.ValueList(), e.budget)
	e.addOperandConditions(fields, operator, rhs, e.negated, "AND", leqlOperatorIsCaseInsensitive(operator), "")
}

func (e *conditionExtractor) visitAllFieldsNocaseCondition(ctx *AllFieldsNocaseConditionContext) {
	if ctx.AllFieldList() == nil || (ctx.ComparisonOp() == nil && ctx.BangOrderingOp() == nil) || ctx.NocaseValue() == nil {
		return
	}
	fields, ok := e.allFieldNamesForCondition(ctx, ctx.AllFieldList())
	if !ok {
		return
	}
	operator, negated := predicateComparison(ctx, e.negated)
	rhs := valueOperand(ctx.NocaseValue().Value(), "", e.budget)
	rhs.Wrapper = OperandNoCase
	e.addOperandConditions(fields, operator, rhs, negated, "AND", !isKeyComparison(operator), "")
}

func (e *conditionExtractor) visitFieldExistsCondition(ctx *FieldExistsConditionContext) {
	if explicit := ctx.KEY_EXISTS(); explicit != nil {
		e.addCondition(strings.TrimSuffix(explicit.GetText(), "/"), "exists", "")
		return
	}
	if negative := ctx.NEGATIVE_BARE(); negative != nil {
		name := negative.GetText()
		if e.isKnownField(name) {
			e.addCondition(name, "exists", "")
		} else {
			e.addCondition("", "keyword", name)
		}
		return
	}
	if ctx.IDENTIFIER() == nil {
		return
	}
	name := ctx.IDENTIFIER().GetText()
	if e.isKnownField(name) {
		e.addCondition(name, "exists", "")
		return
	}
	// Without explicit schema knowledge a bare identifier remains a keyword.
	e.addCondition("", "keyword", name)
}

func (e *conditionExtractor) visitNumberKeywordCondition(ctx *NumberKeywordConditionContext) {
	if ctx.NUMBER() == nil {
		return
	}
	e.addCondition("", "keyword", ctx.NUMBER().GetText())
}

func (e *conditionExtractor) visitVariableCondition(ctx *VariableConditionContext) {
	if ctx.VARIABLE() == nil {
		return
	}
	text := ctx.VARIABLE().GetText()
	e.budget.reserveOutput(1)
	rhs := &Operand{Kind: OperandVariable, Value: text}
	e.addOperandConditions([]string{""}, "keyphrase", rhs, e.negated, "AND", false, "")
}

// addCondition appends a new condition using current extractor state.
func (e *conditionExtractor) addCondition(field, operator, value string) {
	e.appendCondition(Condition{
		Field:     field,
		Operator:  operator,
		Value:     value,
		Negated:   e.negated,
		LogicalOp: e.currentLogicalOp,
	})
	e.currentLogicalOp = "AND"
}

// addFieldValueConditions keeps regex literal classification consistent across
// equality, key comparisons, explicit regex operators, and their NOT variants.
func (e *conditionExtractor) addFieldValueConditions(fields []string, operator string, value IValueContext, negated bool, fieldLogicalOp string) {
	rhs := valueOperand(value, operator, e.budget)
	flags := ""
	if rhs.Kind == OperandRegex {
		flags = rhs.RegexFlags
		switch operator {
		case "=":
			operator = "=~"
		case "!=":
			operator = "!~"
		}
	}
	e.addOperandConditions(fields, operator, rhs, negated, fieldLogicalOp, !isKeyComparison(operator) && strings.Contains(flags, "i"), flags)
}

func (e *conditionExtractor) addOperandConditions(fields []string, operator string, rhs *Operand, negated bool, fieldLogicalOp string, caseInsensitive bool, flags string) {
	alternatives := operandAlternatives(rhs, e.budget)
	value := rhs.Value
	if rhs.Kind == OperandList {
		value = strings.Join(alternatives, ", ")
	}
	for i, field := range fields {
		e.budget.step()
		logicalOp := e.currentLogicalOp
		if i > 0 {
			logicalOp = fieldLogicalOp
		}
		e.appendCondition(Condition{
			Field: field, Operator: operator, Value: value,
			RHS: cloneOperand(rhs, e.budget), Negated: negated,
			RegexFlags: flags, CaseInsensitive: caseInsensitive,
			LogicalOp: logicalOp, Alternatives: alternatives,
		})
	}
	if len(fields) > 0 {
		e.currentLogicalOp = "AND"
	}
}

// validateRegexLiteralUses diagnoses unsupported key operands and grammar-accepted
// regex operands whose operators have no documented regex semantics. Keep best-effort extraction,
// but never silently turn these patterns and flags into scalar comparisons.
func (e *conditionExtractor) validateRegexLiteralUses(tree antlr.Tree) {
	e.budget.step()
	if operator, kind, valid, key := keyPredicateOperand(tree, e.budget); key {
		if !valid {
			e.budget.reserveOutput(1)
			e.errors = append(e.errors, "unsupported key-comparison RHS for "+operator+": expected field name; got "+kind)
		}
		return
	}
	if ip, ok := tree.(*IpValueContext); ok {
		if text, static := staticIPCIDR(ip, e.budget); static && !validIPCIDR(text) {
			e.budget.reserveOutput(1)
			e.errors = append(e.errors, "invalid IP CIDR: "+text)
		}
	}
	if literal, ok := tree.(*ValueContext); ok && literal.REGEX() != nil {
		supported := false
		switch parent := literal.GetParent().(type) {
		case *ValueListItemContext:
			if list, ok := parent.GetParent().(*ValueListContext); ok {
				if _, exclusion := list.GetParent().(*NotEqualListConditionContext); exclusion {
					// != [...] lowers to NOT IN, including regex list items.
					supported = true
				} else if owner, ok := list.GetParent().(interface{ SetOp() ISetOpContext }); ok && owner.SetOp() != nil {
					op := strings.ToLower(owner.SetOp().GetText())
					supported = op == "in" || op == "iin"
				}
			}
		case interface{ RegexMatchOp() IRegexMatchOpContext }:
			supported = true
		case interface{ ComparisonOp() IComparisonOpContext }:
			// Only these conditions classify equality literals as regexes.
			// Other comparisons, such as HAVING, do not extract them.
			switch parent.(type) {
			case *ComparisonConditionContext, *NegatedComparisonConditionContext,
				*PostfixNegatedComparisonConditionContext, *AllFieldsComparisonConditionContext:
				if op := parent.ComparisonOp(); op != nil {
					switch op.GetText() {
					case "=", "!=":
						supported = true
					}
				}
			}
		}
		if !supported {
			e.budget.reserveOutput(1)
			e.errors = append(e.errors, "regex literal is unsupported with this operator or value wrapper: "+literal.GetText())
		}
	}
	for _, child := range tree.GetChildren() {
		e.validateRegexLiteralUses(child)
	}
}

// Validate only static decimal CIDR literals, leaving variables, escaped values,
// and other potentially dynamic IP() arguments to consumers.
func staticIPCIDR(ip *IpValueContext, budget *parseBudget) (string, bool) {
	if token := ip.IP_CIDR(); token != nil {
		return token.GetText(), true
	}
	value, ok := ip.Value().(*ValueContext)
	if !ok || (value.SINGLE_STRING() == nil && value.DOUBLE_STRING() == nil && value.TRIPLE_SINGLE_STRING() == nil && value.TRIPLE_DOUBLE_STRING() == nil) {
		return "", false
	}
	text := extractValue(value, budget)
	if !strings.Contains(text, "/") || !strings.Contains(text, ".") {
		return "", false
	}
	for i := range text {
		if i%1024 == 0 {
			budget.step()
		}
		if c := text[i]; (c < '0' || c > '9') && c != '.' && c != '/' {
			return "", false
		}
	}
	return text, true
}

// Rapid7 documents four IPv4 octets and masks from /1 through /32.
func validIPCIDR(text string) bool {
	address, mask, ok := strings.Cut(text, "/")
	if !ok || strings.Contains(mask, "/") {
		return false
	}
	for i := 0; i < 4; i++ {
		part, rest, hasDot := strings.Cut(address, ".")
		if hasDot != (i < 3) {
			return false
		}
		if _, err := strconv.ParseUint(part, 10, 8); err != nil {
			return false
		}
		address = rest
	}
	bits, err := strconv.ParseUint(mask, 10, 8)
	return err == nil && bits >= 1 && bits <= 32
}

// --- Field and value extraction helpers ---

// extractFieldNames returns the field names from a fieldList context.
func extractFieldNames(ctx IFieldListContext) []string {
	if ctx == nil {
		return nil
	}
	flCtx, ok := ctx.(*FieldListContext)
	if !ok {
		return nil
	}
	var fields []string
	for _, fn := range flCtx.AllFieldName() {
		fields = append(fields, stripQuotes(fn.GetText()))
	}
	return fields
}

// extractAllFieldNames returns the field names from an allFieldList context (ALL(...)).
func extractAllFieldNames(ctx IAllFieldListContext) []string {
	if ctx == nil {
		return nil
	}
	aflCtx, ok := ctx.(*AllFieldListContext)
	if !ok {
		return nil
	}
	var fields []string
	for _, fn := range aflCtx.AllFieldName() {
		fields = append(fields, stripQuotes(fn.GetText()))
	}
	return fields
}

// allFieldNamesForCondition is the single admission point for ALL predicates.
// A cardinality fact requires the typed ALL list and its complete containing
// predicate to be authored and recovery-free; recovered structure remains on
// the parser-diagnostic path.
func (e *conditionExtractor) allFieldNamesForCondition(condition antlr.ParserRuleContext, list IAllFieldListContext) ([]string, bool) {
	if condition == nil || list == nil {
		return nil, false
	}
	if _, ok := list.(*AllFieldListContext); !ok || e.sourceSyntaxDamage[condition] || e.hasRecoveryNode(condition) || e.hasLexicalDamage(condition) || !e.allTokensAuthored(condition) {
		return nil, false
	}
	fields := extractAllFieldNames(list)
	if len(fields) == 0 {
		return nil, false
	}
	if len(fields) == 1 {
		e.allKeyCardinalityRejections++
		e.expressionIncomplete = true
		e.budget.reserveOutput(1)
		e.errors = append(e.errors, "ALL requires at least two keys")
		return nil, false
	}
	return fields, true
}

// allTokensAuthored is limited to the already typed ALL condition subtree and
// prevents inserted ANTLR recovery tokens from supporting a positive fact.
func (e *conditionExtractor) allTokensAuthored(tree antlr.Tree) bool {
	stack := []antlr.Tree{tree}
	for len(stack) > 0 {
		e.budget.step()
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if terminal, ok := node.(antlr.TerminalNode); ok {
			if terminal.GetSymbol() == nil || terminal.GetSymbol().GetTokenIndex() < 0 {
				return false
			}
			continue
		}
		stack = append(stack, node.GetChildren()...)
	}
	return true
}

// extractComparisonOp returns the operator string from a comparisonOp context.
// predicateComparison keeps exclusion local to the predicate leaf: NOT P,
// without claiming the missing/null complement semantics of an inverse operator.
func predicateComparison(ctx interface {
	ComparisonOp() IComparisonOpContext
	BangOrderingOp() IBangOrderingOpContext
}, negated bool) (string, bool) {
	if bang := ctx.BangOrderingOp(); bang != nil {
		switch {
		case bang.GT() != nil:
			return ">", !negated
		case bang.GTE() != nil:
			return ">=", !negated
		case bang.LT() != nil:
			return "<", !negated
		case bang.LTE() != nil:
			return "<=", !negated
		}
	}
	return extractComparisonOp(ctx.ComparisonOp()), negated
}

func extractComparisonOp(ctx IComparisonOpContext) string {
	if ctx == nil {
		return ""
	}
	return ctx.GetText()
}

// extractStringOp returns the lowercase operator name from a stringOp context.
func extractStringOp(ctx IStringOpContext) string {
	if ctx == nil {
		return ""
	}
	text := strings.ToLower(ctx.GetText())
	// Normalize hyphenated operators to underscore-free lowercase names
	switch text {
	case "contains":
		return "contains"
	case "icontains":
		return "icontains"
	case "starts-with":
		return "startswith"
	case "istarts-with":
		return "istartswith"
	case "ends-with":
		return "endswith"
	case "iends-with":
		return "iendswith"
	default:
		return strings.ReplaceAll(text, "-", "")
	}
}

// extractSetOp returns the lowercase operator name from a setOp context.
func extractSetOp(ctx ISetOpContext) string {
	if ctx == nil {
		return ""
	}
	return strings.ToLower(ctx.GetText())
}

// cidrSetOperator turns IN over a list of only IP() items into a CIDR match.
func cidrSetOperator(operator string, list IValueListContext) string {
	if operator == "in" && valueListItemsAllIP(list) {
		return "cidr"
	}
	return operator
}

// extractListStringOp returns the operator name from a listStringOp context.
func extractListStringOp(ctx IListStringOpContext) string {
	if ctx == nil {
		return ""
	}
	text := strings.ToLower(ctx.GetText())
	// Normalize hyphenated LEQL operators to canonical names
	switch text {
	case "contains-any":
		return "contains_any"
	case "icontains-any":
		return "icontains_any"
	case "contains-all":
		return "contains_all"
	case "icontains-all":
		return "icontains_all"
	case "starts-with-any":
		return "startswith_any"
	case "istarts-with-any":
		return "istartswith_any"
	case "ends-with-any":
		return "endswith_any"
	case "iends-with-any":
		return "iendswith_any"
	default:
		return strings.ReplaceAll(text, "-", "_")
	}
}

// extractValue returns the string value from a value context, stripping quotes as needed.
func extractValue(ctx IValueContext, budgets ...*parseBudget) string {
	if ctx == nil {
		return ""
	}
	valCtx, ok := ctx.(*ValueContext)
	if !ok {
		return ctx.GetText()
	}

	if valCtx.ESCAPED_BARE_VALUE() != nil {
		var budget *parseBudget
		if len(budgets) > 0 {
			budget = budgets[0]
		}
		return decodeEscapedBareValue(valCtx.ESCAPED_BARE_VALUE().GetText(), budget)
	}
	if valCtx.DOUBLE_STRING() != nil {
		return stripQuotes(valCtx.DOUBLE_STRING().GetText())
	}
	if valCtx.SINGLE_STRING() != nil {
		return stripQuotes(valCtx.SINGLE_STRING().GetText())
	}
	if valCtx.TRIPLE_SINGLE_STRING() != nil {
		return stripTripleQuotes(valCtx.TRIPLE_SINGLE_STRING().GetText())
	}
	if valCtx.TRIPLE_DOUBLE_STRING() != nil {
		return stripTripleQuotes(valCtx.TRIPLE_DOUBLE_STRING().GetText())
	}
	if valCtx.REGEX() != nil {
		return stripRegexSlashes(valCtx.REGEX().GetText())
	}
	if valCtx.VARIABLE() != nil {
		return valCtx.VARIABLE().GetText()
	}
	// NUMBER, TIME_UNIT, IDENTIFIER: return raw text
	return valCtx.GetText()
}

// extractValueList extracts string values from a valueList context.
func extractValueList(ctx IValueListContext) []string {
	if ctx == nil {
		return nil
	}
	vlCtx, ok := ctx.(*ValueListContext)
	if !ok {
		return nil
	}
	var values []string
	for _, item := range vlCtx.AllValueListItem() {
		itemCtx, ok := item.(*ValueListItemContext)
		if !ok {
			continue
		}
		if itemCtx.IpValue() != nil {
			values = append(values, extractIPValue(itemCtx.IpValue()))
		} else if itemCtx.Value() != nil {
			values = append(values, extractValue(itemCtx.Value()))
		}
	}
	return values
}

// extractValueListWithIP is similar to extractValueList but specifically for IP set conditions.
// It unwraps IP() wrappers from value list items.
func extractValueListWithIP(ctx IValueListContext) []string {
	return extractValueList(ctx)
}

func valueListItemsAllIP(ctx IValueListContext) bool {
	if ctx == nil {
		return false
	}
	vlCtx, ok := ctx.(*ValueListContext)
	if !ok {
		return false
	}
	items := vlCtx.AllValueListItem()
	if len(items) == 0 {
		return false
	}
	for _, item := range items {
		itemCtx, ok := item.(*ValueListItemContext)
		if !ok || itemCtx.IpValue() == nil {
			return false
		}
	}
	return true
}

// extractIPValue unwraps IP(cidr) or IP(value) to get the inner value string.
func extractIPValue(ctx IIpValueContext) string {
	if ctx == nil {
		return ""
	}
	ipCtx, ok := ctx.(*IpValueContext)
	if !ok {
		return ""
	}
	// IP_CIDR token takes priority
	if ipCtx.IP_CIDR() != nil {
		return ipCtx.IP_CIDR().GetText()
	}
	if ipCtx.Value() != nil {
		return extractValue(ipCtx.Value())
	}
	return ""
}

// --- String processing helpers ---

// stripQuotes removes surrounding single or double quotes from a string.
func stripQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// stripTripleQuotes removes surrounding single-quote or double-quote triples.
func stripTripleQuotes(s string) string {
	if len(s) >= 6 {
		if strings.HasPrefix(s, `"""`) && strings.HasSuffix(s, `"""`) {
			return s[3 : len(s)-3]
		}
		if strings.HasPrefix(s, "'''") && strings.HasSuffix(s, "'''") {
			return s[3 : len(s)-3]
		}
	}
	return s
}

// stripRegexSlashes removes surrounding /.../ and optional flags from a regex literal.
func stripRegexSlashes(s string) string {
	if len(s) < 2 || s[0] != '/' {
		return s
	}
	// Find the closing slash
	lastSlash := strings.LastIndex(s, "/")
	if lastSlash <= 0 {
		return s
	}
	// Return the pattern between the slashes (flags are discarded for the value)
	return s[1:lastSlash]
}

func regexLiteralFlags(s string) string {
	if len(s) < 2 || s[0] != '/' {
		return ""
	}
	lastSlash := strings.LastIndex(s, "/")
	if lastSlash <= 0 {
		return ""
	}
	return s[lastSlash+1:]
}

func regexValueHasCaseInsensitiveFlag(s string) bool {
	return strings.Contains(regexLiteralFlags(s), "i")
}

// leqlOperatorIsCaseInsensitive reports the I-prefixed operators (ICONTAINS,
// IIN, ICONTAINS-ANY, ...); IN starts with I but is case-sensitive.
func leqlOperatorIsCaseInsensitive(op string) bool {
	op = strings.ToUpper(strings.TrimSpace(op))
	return op != "IN" && strings.HasPrefix(op, "I")
}

// --- Exported utility functions ---

// ClassifyFieldProvenance determines where a field originates relative to joins.
// LEQL does not support joins, so this always returns ProvenanceMain.
func ClassifyFieldProvenance(_ *ParseResult, _ string) FieldProvenance {
	return ProvenanceMain
}

// DeduplicateConditions removes duplicate predicates while preserving matching
// metadata, including typed RHS syntax and strict versus loose WHERE provenance.
func DeduplicateConditions(conditions []Condition) []Condition {
	if len(conditions) == 0 {
		return conditions
	}

	seen := make(map[string]bool)
	result := make([]Condition, 0, len(conditions))

	for _, cond := range conditions {
		key := conditionDedupKey(cond)
		if key == "" || !seen[key] {
			seen[key] = true
			result = append(result, cond)
		}
	}

	return result
}

func conditionDedupKey(cond Condition) string {
	// Fold only valid strings: Unicode case folding would replace invalid bytes.
	if utf8.ValidString(cond.Field) {
		cond.Field = strings.ToLower(cond.Field)
	}
	if utf8.ValidString(cond.SourceField) {
		cond.SourceField = strings.ToLower(cond.SourceField)
	}
	cond.PipeStage = 0
	cond.LogicalOp = ""
	if len(cond.Alternatives) == 0 {
		cond.Alternatives = nil
	}
	encoded, err := json.Marshal(cond)
	if err != nil {
		// Caller-built operands can contain cycles. An unencodable predicate
		// has no reliable identity and must not remove another predicate.
		return ""
	}
	// JSON replaces invalid UTF-8. Supplement its canonical identity with each
	// invalid string's traversal position, byte length and original bytes.
	var invalid []byte
	var position uint64
	for _, value := range []string{cond.Field, cond.Operator, cond.Value, cond.RegexFlags, cond.SourceField} {
		invalid = appendInvalidDedupString(invalid, value, &position)
	}
	for _, value := range cond.Alternatives {
		invalid = appendInvalidDedupString(invalid, value, &position)
	}
	// Marshal has already rejected cycles, so the operand walk is acyclic.
	invalid = appendInvalidDedupOperands(invalid, cond.RHS, &position)
	if len(invalid) > 0 {
		// JSON never contains an unescaped NUL byte; this separates the suffix.
		encoded = append(encoded, 0)
		encoded = append(encoded, invalid...)
	}
	return string(encoded)
}

func appendInvalidDedupString(key []byte, value string, position *uint64) []byte {
	if !utf8.ValidString(value) {
		key = binary.AppendUvarint(key, *position)
		key = binary.AppendUvarint(key, uint64(len(value)))
		key = append(key, value...)
	}
	*position++
	return key
}

func appendInvalidDedupOperands(key []byte, operand *Operand, position *uint64) []byte {
	if operand == nil {
		return key
	}
	for _, value := range []string{string(operand.Kind), operand.Value, operand.RegexFlags, string(operand.Wrapper)} {
		key = appendInvalidDedupString(key, value, position)
	}
	for i := range operand.Items {
		key = appendInvalidDedupOperands(key, &operand.Items[i], position)
	}
	return key
}

func boolKey(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

// IsStatisticalQuery returns true if the query contains a calculate clause.
func IsStatisticalQuery(result *ParseResult) bool {
	if result == nil {
		return false
	}
	for _, cmd := range result.Commands {
		if cmd == "calculate" {
			return true
		}
	}
	return false
}

// HasUnmappedComputedFields returns whether any computed field could not be traced back
// to a source field. LEQL does not have eval/extend, so this always returns false.
//
//go:noinline
func HasUnmappedComputedFields(_ *ParseResult) bool {
	return false
}

// HasComplexWhereConditions returns true if any condition uses regex or cidr operators.
func HasComplexWhereConditions(result *ParseResult) bool {
	if result == nil {
		return false
	}
	complexOperators := map[string]bool{
		"regex": true,
		"=~":    true,
		"!~":    true,
		"cidr":  true,
	}

	for _, cond := range result.Conditions {
		if complexOperators[cond.Operator] {
			return true
		}
	}
	return false
}

// GetEventTypeFromConditions returns a known event type only when the complete
// Boolean expression requires one positive literal EventID/EventCode match.
// Unknown predicates cannot establish a type; every OR arm must require the
// same type. Incomplete expressions, errors, ambiguous legacy flat results
// and malformed or over-budget trees fail closed. This is a conservative inference, not a query evaluator.
func GetEventTypeFromConditions(result *ParseResult) string {
	return eventTypeProof(result)
}

// Escaped bare values use a backslash to quote punctuation, including a literal
// backslash. Reserve the complete scan before allocating the decoded buffer.
func decodeEscapedBareValue(text string, budget *parseBudget) string {
	for range len(text) {
		budget.step()
	}
	var decoded strings.Builder
	decoded.Grow(len(text))
	for i := 0; i < len(text); i++ {
		if text[i] == '\\' && i+1 < len(text) {
			i++
		}
		decoded.WriteByte(text[i])
	}
	return decoded.String()
}
