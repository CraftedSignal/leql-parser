package leql

import "github.com/antlr4-go/antlr/v4"

// Rapid7 supports variables only within a WHERE clause. Keep the recovered
// operands and expression available, but report out-of-scope uses to callers.
func (e *conditionExtractor) validateVariableScopes(tree antlr.Tree, inWhere bool) {
	e.budget.step()
	if _, ok := tree.(*WhereClauseContext); ok {
		inWhere = true
	}
	if value, ok := tree.(*ValueContext); ok && inWhere && value.VARIABLE() != nil {
		owner := value.GetParent()
		switch owner.(type) {
		case *NocaseValueContext, *IpValueContext:
			owner = owner.GetParent()
		}
		if predicate, ok := owner.(interface {
			ComparisonOp() IComparisonOpContext
			BangOrderingOp() IBangOrderingOpContext
		}); ok {
			op, _ := predicateComparison(predicate, false)
			switch op {
			case "<", "<=", ">", ">=":
				e.budget.reserveOutput(1)
				e.errors = append(e.errors, "variable reference is not supported with ordering operator "+op+": "+value.VARIABLE().GetText())
			}
		}
	}
	if terminal, ok := tree.(antlr.TerminalNode); ok {
		token := terminal.GetSymbol()
		if token != nil && token.GetTokenType() == LEQLParserVARIABLE && !inWhere {
			e.budget.reserveOutput(1)
			e.errors = append(e.errors, "variable reference is only supported in where: "+token.GetText())
		}
		return
	}
	for _, child := range tree.GetChildren() {
		e.validateVariableScopes(child, inWhere)
	}
}
