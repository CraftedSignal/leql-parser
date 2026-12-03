package leql

import (
	"strconv"

	"github.com/antlr4-go/antlr/v4"
)

// The grammar permits juxtaposition so recovery can retain both predicates.
// Validate the boundary between complete expressions, rather than individual
// token kinds: punctuation within a value, list, or explicit operator is not an
// implicit conjunction. ANTLR token offsets count original Unicode code points;
// only skipped whitespace can separate two intact expression spans.
func (e *conditionExtractor) validateImplicitAdjacency(tree antlr.ParseTree) {
	stack := []antlr.Tree{tree}
	for len(stack) > 0 {
		e.budget.step()
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if implicit, ok := node.(*ImplicitAndExprContext); ok {
			expressions := implicit.AllExpression()
			if len(expressions) == 2 && !e.adjacentRegexShorthand(expressions) {
				left, right := expressions[0].GetStop(), expressions[1].GetStart()
				if left != nil && right != nil && left.GetStop() >= 0 && right.GetStart() >= 0 && right.GetStart() <= left.GetStop()+1 {
					e.budget.reserveOutput(1)
					e.errors = append(e.errors, "expected whitespace between implicit expressions at "+strconv.Itoa(right.GetLine())+":"+strconv.Itoa(right.GetColumn()))
					e.expressionIncomplete = true
					// Clause ownership also prevents an invalid FROM selection
					// from being exposed as an authoritative independent tree.
					for parent := implicit.GetParent(); parent != nil; parent = parent.GetParent() {
						e.budget.step()
						switch clause := parent.(type) {
						case *FromClauseContext:
							if e.sourceSyntaxDamage == nil {
								e.sourceSyntaxDamage = make(map[antlr.ParserRuleContext]bool)
							}
							e.sourceSyntaxDamage[clause] = true
						}
					}
				}
			}
		}
		stack = append(stack, node.GetChildren()...)
	}
}

// Bare-name/regex shorthand predates implicit whitespace validation and is
// documented separately from neighboring predicates. This exception is based
// on syntax, regardless of whether KnownFields gives the name a field role.
func (e *conditionExtractor) adjacentRegexShorthand(expressions []IExpressionContext) bool {
	left, ok := e.andBoundary(expressions[0], false).(*ConditionExprContext)
	if !ok || left.Condition() == nil {
		return false
	}
	bare, ok := left.Condition().(*FieldExistsConditionContext)
	if !ok || (bare.IDENTIFIER() == nil && bare.NEGATIVE_BARE() == nil) {
		return false
	}
	right, ok := e.andBoundary(expressions[1], true).(*RegexExprContext)
	if !ok || right.RegexSearch() == nil {
		return false
	}
	_, ok = right.RegexSearch().(*RegexPatternContext)
	return ok
}
