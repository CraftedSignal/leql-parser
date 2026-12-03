// Code generated from LEQLParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package leql // LEQLParser
import "github.com/antlr4-go/antlr/v4"

// BaseLEQLParserListener is a complete listener for a parse tree produced by LEQLParser.
type BaseLEQLParserListener struct{}

var _ LEQLParserListener = &BaseLEQLParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseLEQLParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseLEQLParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseLEQLParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseLEQLParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterQuery is called when production query is entered.
func (s *BaseLEQLParserListener) EnterQuery(ctx *QueryContext) {}

// ExitQuery is called when production query is exited.
func (s *BaseLEQLParserListener) ExitQuery(ctx *QueryContext) {}

// EnterFromClause is called when production fromClause is entered.
func (s *BaseLEQLParserListener) EnterFromClause(ctx *FromClauseContext) {}

// ExitFromClause is called when production fromClause is exited.
func (s *BaseLEQLParserListener) ExitFromClause(ctx *FromClauseContext) {}

// EnterSelectClause is called when production selectClause is entered.
func (s *BaseLEQLParserListener) EnterSelectClause(ctx *SelectClauseContext) {}

// ExitSelectClause is called when production selectClause is exited.
func (s *BaseLEQLParserListener) ExitSelectClause(ctx *SelectClauseContext) {}

// EnterSelectFieldList is called when production selectFieldList is entered.
func (s *BaseLEQLParserListener) EnterSelectFieldList(ctx *SelectFieldListContext) {}

// ExitSelectFieldList is called when production selectFieldList is exited.
func (s *BaseLEQLParserListener) ExitSelectFieldList(ctx *SelectFieldListContext) {}

// EnterSelectField is called when production selectField is entered.
func (s *BaseLEQLParserListener) EnterSelectField(ctx *SelectFieldContext) {}

// ExitSelectField is called when production selectField is exited.
func (s *BaseLEQLParserListener) ExitSelectField(ctx *SelectFieldContext) {}

// EnterWhereClause is called when production whereClause is entered.
func (s *BaseLEQLParserListener) EnterWhereClause(ctx *WhereClauseContext) {}

// ExitWhereClause is called when production whereClause is exited.
func (s *BaseLEQLParserListener) ExitWhereClause(ctx *WhereClauseContext) {}

// EnterNotExpr is called when production notExpr is entered.
func (s *BaseLEQLParserListener) EnterNotExpr(ctx *NotExprContext) {}

// ExitNotExpr is called when production notExpr is exited.
func (s *BaseLEQLParserListener) ExitNotExpr(ctx *NotExprContext) {}

// EnterConditionExpr is called when production conditionExpr is entered.
func (s *BaseLEQLParserListener) EnterConditionExpr(ctx *ConditionExprContext) {}

// ExitConditionExpr is called when production conditionExpr is exited.
func (s *BaseLEQLParserListener) ExitConditionExpr(ctx *ConditionExprContext) {}

// EnterPrefixHyphenExpr is called when production prefixHyphenExpr is entered.
func (s *BaseLEQLParserListener) EnterPrefixHyphenExpr(ctx *PrefixHyphenExprContext) {}

// ExitPrefixHyphenExpr is called when production prefixHyphenExpr is exited.
func (s *BaseLEQLParserListener) ExitPrefixHyphenExpr(ctx *PrefixHyphenExprContext) {}

// EnterOrExpr is called when production orExpr is entered.
func (s *BaseLEQLParserListener) EnterOrExpr(ctx *OrExprContext) {}

// ExitOrExpr is called when production orExpr is exited.
func (s *BaseLEQLParserListener) ExitOrExpr(ctx *OrExprContext) {}

// EnterRegexExpr is called when production regexExpr is entered.
func (s *BaseLEQLParserListener) EnterRegexExpr(ctx *RegexExprContext) {}

// ExitRegexExpr is called when production regexExpr is exited.
func (s *BaseLEQLParserListener) ExitRegexExpr(ctx *RegexExprContext) {}

// EnterImplicitAndExpr is called when production implicitAndExpr is entered.
func (s *BaseLEQLParserListener) EnterImplicitAndExpr(ctx *ImplicitAndExprContext) {}

// ExitImplicitAndExpr is called when production implicitAndExpr is exited.
func (s *BaseLEQLParserListener) ExitImplicitAndExpr(ctx *ImplicitAndExprContext) {}

// EnterNestedWhereExpr is called when production nestedWhereExpr is entered.
func (s *BaseLEQLParserListener) EnterNestedWhereExpr(ctx *NestedWhereExprContext) {}

// ExitNestedWhereExpr is called when production nestedWhereExpr is exited.
func (s *BaseLEQLParserListener) ExitNestedWhereExpr(ctx *NestedWhereExprContext) {}

// EnterKeywordExpr is called when production keywordExpr is entered.
func (s *BaseLEQLParserListener) EnterKeywordExpr(ctx *KeywordExprContext) {}

// ExitKeywordExpr is called when production keywordExpr is exited.
func (s *BaseLEQLParserListener) ExitKeywordExpr(ctx *KeywordExprContext) {}

// EnterParenExpr is called when production parenExpr is entered.
func (s *BaseLEQLParserListener) EnterParenExpr(ctx *ParenExprContext) {}

// ExitParenExpr is called when production parenExpr is exited.
func (s *BaseLEQLParserListener) ExitParenExpr(ctx *ParenExprContext) {}

// EnterAndExpr is called when production andExpr is entered.
func (s *BaseLEQLParserListener) EnterAndExpr(ctx *AndExprContext) {}

// ExitAndExpr is called when production andExpr is exited.
func (s *BaseLEQLParserListener) ExitAndExpr(ctx *AndExprContext) {}

// EnterComparisonCondition is called when production comparisonCondition is entered.
func (s *BaseLEQLParserListener) EnterComparisonCondition(ctx *ComparisonConditionContext) {}

// ExitComparisonCondition is called when production comparisonCondition is exited.
func (s *BaseLEQLParserListener) ExitComparisonCondition(ctx *ComparisonConditionContext) {}

// EnterRegexMatchCondition is called when production regexMatchCondition is entered.
func (s *BaseLEQLParserListener) EnterRegexMatchCondition(ctx *RegexMatchConditionContext) {}

// ExitRegexMatchCondition is called when production regexMatchCondition is exited.
func (s *BaseLEQLParserListener) ExitRegexMatchCondition(ctx *RegexMatchConditionContext) {}

// EnterStringCondition is called when production stringCondition is entered.
func (s *BaseLEQLParserListener) EnterStringCondition(ctx *StringConditionContext) {}

// ExitStringCondition is called when production stringCondition is exited.
func (s *BaseLEQLParserListener) ExitStringCondition(ctx *StringConditionContext) {}

// EnterSetCondition is called when production setCondition is entered.
func (s *BaseLEQLParserListener) EnterSetCondition(ctx *SetConditionContext) {}

// ExitSetCondition is called when production setCondition is exited.
func (s *BaseLEQLParserListener) ExitSetCondition(ctx *SetConditionContext) {}

// EnterListStringCondition is called when production listStringCondition is entered.
func (s *BaseLEQLParserListener) EnterListStringCondition(ctx *ListStringConditionContext) {}

// ExitListStringCondition is called when production listStringCondition is exited.
func (s *BaseLEQLParserListener) ExitListStringCondition(ctx *ListStringConditionContext) {}

// EnterNotEqualListCondition is called when production notEqualListCondition is entered.
func (s *BaseLEQLParserListener) EnterNotEqualListCondition(ctx *NotEqualListConditionContext) {}

// ExitNotEqualListCondition is called when production notEqualListCondition is exited.
func (s *BaseLEQLParserListener) ExitNotEqualListCondition(ctx *NotEqualListConditionContext) {}

// EnterNegatedComparisonCondition is called when production negatedComparisonCondition is entered.
func (s *BaseLEQLParserListener) EnterNegatedComparisonCondition(ctx *NegatedComparisonConditionContext) {
}

// ExitNegatedComparisonCondition is called when production negatedComparisonCondition is exited.
func (s *BaseLEQLParserListener) ExitNegatedComparisonCondition(ctx *NegatedComparisonConditionContext) {
}

// EnterNegatedRegexMatchCondition is called when production negatedRegexMatchCondition is entered.
func (s *BaseLEQLParserListener) EnterNegatedRegexMatchCondition(ctx *NegatedRegexMatchConditionContext) {
}

// ExitNegatedRegexMatchCondition is called when production negatedRegexMatchCondition is exited.
func (s *BaseLEQLParserListener) ExitNegatedRegexMatchCondition(ctx *NegatedRegexMatchConditionContext) {
}

// EnterNegatedStringCondition is called when production negatedStringCondition is entered.
func (s *BaseLEQLParserListener) EnterNegatedStringCondition(ctx *NegatedStringConditionContext) {}

// ExitNegatedStringCondition is called when production negatedStringCondition is exited.
func (s *BaseLEQLParserListener) ExitNegatedStringCondition(ctx *NegatedStringConditionContext) {}

// EnterNegatedSetCondition is called when production negatedSetCondition is entered.
func (s *BaseLEQLParserListener) EnterNegatedSetCondition(ctx *NegatedSetConditionContext) {}

// ExitNegatedSetCondition is called when production negatedSetCondition is exited.
func (s *BaseLEQLParserListener) ExitNegatedSetCondition(ctx *NegatedSetConditionContext) {}

// EnterNegatedListStringCondition is called when production negatedListStringCondition is entered.
func (s *BaseLEQLParserListener) EnterNegatedListStringCondition(ctx *NegatedListStringConditionContext) {
}

// ExitNegatedListStringCondition is called when production negatedListStringCondition is exited.
func (s *BaseLEQLParserListener) ExitNegatedListStringCondition(ctx *NegatedListStringConditionContext) {
}

// EnterPostfixNegatedComparisonCondition is called when production postfixNegatedComparisonCondition is entered.
func (s *BaseLEQLParserListener) EnterPostfixNegatedComparisonCondition(ctx *PostfixNegatedComparisonConditionContext) {
}

// ExitPostfixNegatedComparisonCondition is called when production postfixNegatedComparisonCondition is exited.
func (s *BaseLEQLParserListener) ExitPostfixNegatedComparisonCondition(ctx *PostfixNegatedComparisonConditionContext) {
}

// EnterPostfixNegatedRegexMatchCondition is called when production postfixNegatedRegexMatchCondition is entered.
func (s *BaseLEQLParserListener) EnterPostfixNegatedRegexMatchCondition(ctx *PostfixNegatedRegexMatchConditionContext) {
}

// ExitPostfixNegatedRegexMatchCondition is called when production postfixNegatedRegexMatchCondition is exited.
func (s *BaseLEQLParserListener) ExitPostfixNegatedRegexMatchCondition(ctx *PostfixNegatedRegexMatchConditionContext) {
}

// EnterPostfixNegatedStringCondition is called when production postfixNegatedStringCondition is entered.
func (s *BaseLEQLParserListener) EnterPostfixNegatedStringCondition(ctx *PostfixNegatedStringConditionContext) {
}

// ExitPostfixNegatedStringCondition is called when production postfixNegatedStringCondition is exited.
func (s *BaseLEQLParserListener) ExitPostfixNegatedStringCondition(ctx *PostfixNegatedStringConditionContext) {
}

// EnterPostfixNegatedSetCondition is called when production postfixNegatedSetCondition is entered.
func (s *BaseLEQLParserListener) EnterPostfixNegatedSetCondition(ctx *PostfixNegatedSetConditionContext) {
}

// ExitPostfixNegatedSetCondition is called when production postfixNegatedSetCondition is exited.
func (s *BaseLEQLParserListener) ExitPostfixNegatedSetCondition(ctx *PostfixNegatedSetConditionContext) {
}

// EnterPostfixNegatedListStringCondition is called when production postfixNegatedListStringCondition is entered.
func (s *BaseLEQLParserListener) EnterPostfixNegatedListStringCondition(ctx *PostfixNegatedListStringConditionContext) {
}

// ExitPostfixNegatedListStringCondition is called when production postfixNegatedListStringCondition is exited.
func (s *BaseLEQLParserListener) ExitPostfixNegatedListStringCondition(ctx *PostfixNegatedListStringConditionContext) {
}

// EnterNocaseCondition is called when production nocaseCondition is entered.
func (s *BaseLEQLParserListener) EnterNocaseCondition(ctx *NocaseConditionContext) {}

// ExitNocaseCondition is called when production nocaseCondition is exited.
func (s *BaseLEQLParserListener) ExitNocaseCondition(ctx *NocaseConditionContext) {}

// EnterIpCondition is called when production ipCondition is entered.
func (s *BaseLEQLParserListener) EnterIpCondition(ctx *IpConditionContext) {}

// ExitIpCondition is called when production ipCondition is exited.
func (s *BaseLEQLParserListener) ExitIpCondition(ctx *IpConditionContext) {}

// EnterIpSetCondition is called when production ipSetCondition is entered.
func (s *BaseLEQLParserListener) EnterIpSetCondition(ctx *IpSetConditionContext) {}

// ExitIpSetCondition is called when production ipSetCondition is exited.
func (s *BaseLEQLParserListener) ExitIpSetCondition(ctx *IpSetConditionContext) {}

// EnterAllFieldsComparisonCondition is called when production allFieldsComparisonCondition is entered.
func (s *BaseLEQLParserListener) EnterAllFieldsComparisonCondition(ctx *AllFieldsComparisonConditionContext) {
}

// ExitAllFieldsComparisonCondition is called when production allFieldsComparisonCondition is exited.
func (s *BaseLEQLParserListener) ExitAllFieldsComparisonCondition(ctx *AllFieldsComparisonConditionContext) {
}

// EnterAllFieldsIpCondition is called when production allFieldsIpCondition is entered.
func (s *BaseLEQLParserListener) EnterAllFieldsIpCondition(ctx *AllFieldsIpConditionContext) {}

// ExitAllFieldsIpCondition is called when production allFieldsIpCondition is exited.
func (s *BaseLEQLParserListener) ExitAllFieldsIpCondition(ctx *AllFieldsIpConditionContext) {}

// EnterAllFieldsSetCondition is called when production allFieldsSetCondition is entered.
func (s *BaseLEQLParserListener) EnterAllFieldsSetCondition(ctx *AllFieldsSetConditionContext) {}

// ExitAllFieldsSetCondition is called when production allFieldsSetCondition is exited.
func (s *BaseLEQLParserListener) ExitAllFieldsSetCondition(ctx *AllFieldsSetConditionContext) {}

// EnterAllFieldsStringCondition is called when production allFieldsStringCondition is entered.
func (s *BaseLEQLParserListener) EnterAllFieldsStringCondition(ctx *AllFieldsStringConditionContext) {
}

// ExitAllFieldsStringCondition is called when production allFieldsStringCondition is exited.
func (s *BaseLEQLParserListener) ExitAllFieldsStringCondition(ctx *AllFieldsStringConditionContext) {}

// EnterAllFieldsListStringCondition is called when production allFieldsListStringCondition is entered.
func (s *BaseLEQLParserListener) EnterAllFieldsListStringCondition(ctx *AllFieldsListStringConditionContext) {
}

// ExitAllFieldsListStringCondition is called when production allFieldsListStringCondition is exited.
func (s *BaseLEQLParserListener) ExitAllFieldsListStringCondition(ctx *AllFieldsListStringConditionContext) {
}

// EnterAllFieldsNocaseCondition is called when production allFieldsNocaseCondition is entered.
func (s *BaseLEQLParserListener) EnterAllFieldsNocaseCondition(ctx *AllFieldsNocaseConditionContext) {
}

// ExitAllFieldsNocaseCondition is called when production allFieldsNocaseCondition is exited.
func (s *BaseLEQLParserListener) ExitAllFieldsNocaseCondition(ctx *AllFieldsNocaseConditionContext) {}

// EnterFieldExistsCondition is called when production fieldExistsCondition is entered.
func (s *BaseLEQLParserListener) EnterFieldExistsCondition(ctx *FieldExistsConditionContext) {}

// ExitFieldExistsCondition is called when production fieldExistsCondition is exited.
func (s *BaseLEQLParserListener) ExitFieldExistsCondition(ctx *FieldExistsConditionContext) {}

// EnterNumberKeywordCondition is called when production numberKeywordCondition is entered.
func (s *BaseLEQLParserListener) EnterNumberKeywordCondition(ctx *NumberKeywordConditionContext) {}

// ExitNumberKeywordCondition is called when production numberKeywordCondition is exited.
func (s *BaseLEQLParserListener) ExitNumberKeywordCondition(ctx *NumberKeywordConditionContext) {}

// EnterVariableCondition is called when production variableCondition is entered.
func (s *BaseLEQLParserListener) EnterVariableCondition(ctx *VariableConditionContext) {}

// ExitVariableCondition is called when production variableCondition is exited.
func (s *BaseLEQLParserListener) ExitVariableCondition(ctx *VariableConditionContext) {}

// EnterQuotedKeyword is called when production quotedKeyword is entered.
func (s *BaseLEQLParserListener) EnterQuotedKeyword(ctx *QuotedKeywordContext) {}

// ExitQuotedKeyword is called when production quotedKeyword is exited.
func (s *BaseLEQLParserListener) ExitQuotedKeyword(ctx *QuotedKeywordContext) {}

// EnterSingleQuotedKeyword is called when production singleQuotedKeyword is entered.
func (s *BaseLEQLParserListener) EnterSingleQuotedKeyword(ctx *SingleQuotedKeywordContext) {}

// ExitSingleQuotedKeyword is called when production singleQuotedKeyword is exited.
func (s *BaseLEQLParserListener) ExitSingleQuotedKeyword(ctx *SingleQuotedKeywordContext) {}

// EnterTripleDoubleQuotedKeyword is called when production tripleDoubleQuotedKeyword is entered.
func (s *BaseLEQLParserListener) EnterTripleDoubleQuotedKeyword(ctx *TripleDoubleQuotedKeywordContext) {
}

// ExitTripleDoubleQuotedKeyword is called when production tripleDoubleQuotedKeyword is exited.
func (s *BaseLEQLParserListener) ExitTripleDoubleQuotedKeyword(ctx *TripleDoubleQuotedKeywordContext) {
}

// EnterTripleSingleQuotedKeyword is called when production tripleSingleQuotedKeyword is entered.
func (s *BaseLEQLParserListener) EnterTripleSingleQuotedKeyword(ctx *TripleSingleQuotedKeywordContext) {
}

// ExitTripleSingleQuotedKeyword is called when production tripleSingleQuotedKeyword is exited.
func (s *BaseLEQLParserListener) ExitTripleSingleQuotedKeyword(ctx *TripleSingleQuotedKeywordContext) {
}

// EnterEscapedKeyword is called when production escapedKeyword is entered.
func (s *BaseLEQLParserListener) EnterEscapedKeyword(ctx *EscapedKeywordContext) {}

// ExitEscapedKeyword is called when production escapedKeyword is exited.
func (s *BaseLEQLParserListener) ExitEscapedKeyword(ctx *EscapedKeywordContext) {}

// EnterNegativeBareKeyword is called when production negativeBareKeyword is entered.
func (s *BaseLEQLParserListener) EnterNegativeBareKeyword(ctx *NegativeBareKeywordContext) {}

// ExitNegativeBareKeyword is called when production negativeBareKeyword is exited.
func (s *BaseLEQLParserListener) ExitNegativeBareKeyword(ctx *NegativeBareKeywordContext) {}

// EnterLeadingHyphenKeyword is called when production leadingHyphenKeyword is entered.
func (s *BaseLEQLParserListener) EnterLeadingHyphenKeyword(ctx *LeadingHyphenKeywordContext) {}

// ExitLeadingHyphenKeyword is called when production leadingHyphenKeyword is exited.
func (s *BaseLEQLParserListener) ExitLeadingHyphenKeyword(ctx *LeadingHyphenKeywordContext) {}

// EnterRegexPattern is called when production regexPattern is entered.
func (s *BaseLEQLParserListener) EnterRegexPattern(ctx *RegexPatternContext) {}

// ExitRegexPattern is called when production regexPattern is exited.
func (s *BaseLEQLParserListener) ExitRegexPattern(ctx *RegexPatternContext) {}

// EnterFieldList is called when production fieldList is entered.
func (s *BaseLEQLParserListener) EnterFieldList(ctx *FieldListContext) {}

// ExitFieldList is called when production fieldList is exited.
func (s *BaseLEQLParserListener) ExitFieldList(ctx *FieldListContext) {}

// EnterAllFieldList is called when production allFieldList is entered.
func (s *BaseLEQLParserListener) EnterAllFieldList(ctx *AllFieldListContext) {}

// ExitAllFieldList is called when production allFieldList is exited.
func (s *BaseLEQLParserListener) ExitAllFieldList(ctx *AllFieldListContext) {}

// EnterFieldName is called when production fieldName is entered.
func (s *BaseLEQLParserListener) EnterFieldName(ctx *FieldNameContext) {}

// ExitFieldName is called when production fieldName is exited.
func (s *BaseLEQLParserListener) ExitFieldName(ctx *FieldNameContext) {}

// EnterComparisonOp is called when production comparisonOp is entered.
func (s *BaseLEQLParserListener) EnterComparisonOp(ctx *ComparisonOpContext) {}

// ExitComparisonOp is called when production comparisonOp is exited.
func (s *BaseLEQLParserListener) ExitComparisonOp(ctx *ComparisonOpContext) {}

// EnterBangOrderingOp is called when production bangOrderingOp is entered.
func (s *BaseLEQLParserListener) EnterBangOrderingOp(ctx *BangOrderingOpContext) {}

// ExitBangOrderingOp is called when production bangOrderingOp is exited.
func (s *BaseLEQLParserListener) ExitBangOrderingOp(ctx *BangOrderingOpContext) {}

// EnterRegexMatchOp is called when production regexMatchOp is entered.
func (s *BaseLEQLParserListener) EnterRegexMatchOp(ctx *RegexMatchOpContext) {}

// ExitRegexMatchOp is called when production regexMatchOp is exited.
func (s *BaseLEQLParserListener) ExitRegexMatchOp(ctx *RegexMatchOpContext) {}

// EnterStringOp is called when production stringOp is entered.
func (s *BaseLEQLParserListener) EnterStringOp(ctx *StringOpContext) {}

// ExitStringOp is called when production stringOp is exited.
func (s *BaseLEQLParserListener) ExitStringOp(ctx *StringOpContext) {}

// EnterSetOp is called when production setOp is entered.
func (s *BaseLEQLParserListener) EnterSetOp(ctx *SetOpContext) {}

// ExitSetOp is called when production setOp is exited.
func (s *BaseLEQLParserListener) ExitSetOp(ctx *SetOpContext) {}

// EnterListStringOp is called when production listStringOp is entered.
func (s *BaseLEQLParserListener) EnterListStringOp(ctx *ListStringOpContext) {}

// ExitListStringOp is called when production listStringOp is exited.
func (s *BaseLEQLParserListener) ExitListStringOp(ctx *ListStringOpContext) {}

// EnterValue is called when production value is entered.
func (s *BaseLEQLParserListener) EnterValue(ctx *ValueContext) {}

// ExitValue is called when production value is exited.
func (s *BaseLEQLParserListener) ExitValue(ctx *ValueContext) {}

// EnterNocaseValue is called when production nocaseValue is entered.
func (s *BaseLEQLParserListener) EnterNocaseValue(ctx *NocaseValueContext) {}

// ExitNocaseValue is called when production nocaseValue is exited.
func (s *BaseLEQLParserListener) ExitNocaseValue(ctx *NocaseValueContext) {}

// EnterIpValue is called when production ipValue is entered.
func (s *BaseLEQLParserListener) EnterIpValue(ctx *IpValueContext) {}

// ExitIpValue is called when production ipValue is exited.
func (s *BaseLEQLParserListener) ExitIpValue(ctx *IpValueContext) {}

// EnterValueList is called when production valueList is entered.
func (s *BaseLEQLParserListener) EnterValueList(ctx *ValueListContext) {}

// ExitValueList is called when production valueList is exited.
func (s *BaseLEQLParserListener) ExitValueList(ctx *ValueListContext) {}

// EnterValueListItem is called when production valueListItem is entered.
func (s *BaseLEQLParserListener) EnterValueListItem(ctx *ValueListItemContext) {}

// ExitValueListItem is called when production valueListItem is exited.
func (s *BaseLEQLParserListener) ExitValueListItem(ctx *ValueListItemContext) {}

// EnterGroupbyClause is called when production groupbyClause is entered.
func (s *BaseLEQLParserListener) EnterGroupbyClause(ctx *GroupbyClauseContext) {}

// ExitGroupbyClause is called when production groupbyClause is exited.
func (s *BaseLEQLParserListener) ExitGroupbyClause(ctx *GroupbyClauseContext) {}

// EnterHavingClause is called when production havingClause is entered.
func (s *BaseLEQLParserListener) EnterHavingClause(ctx *HavingClauseContext) {}

// ExitHavingClause is called when production havingClause is exited.
func (s *BaseLEQLParserListener) ExitHavingClause(ctx *HavingClauseContext) {}

// EnterHavingCondition is called when production havingCondition is entered.
func (s *BaseLEQLParserListener) EnterHavingCondition(ctx *HavingConditionContext) {}

// ExitHavingCondition is called when production havingCondition is exited.
func (s *BaseLEQLParserListener) ExitHavingCondition(ctx *HavingConditionContext) {}

// EnterHavingPercentileFunction is called when production havingPercentileFunction is entered.
func (s *BaseLEQLParserListener) EnterHavingPercentileFunction(ctx *HavingPercentileFunctionContext) {
}

// ExitHavingPercentileFunction is called when production havingPercentileFunction is exited.
func (s *BaseLEQLParserListener) ExitHavingPercentileFunction(ctx *HavingPercentileFunctionContext) {}

// EnterCalculateClause is called when production calculateClause is entered.
func (s *BaseLEQLParserListener) EnterCalculateClause(ctx *CalculateClauseContext) {}

// ExitCalculateClause is called when production calculateClause is exited.
func (s *BaseLEQLParserListener) ExitCalculateClause(ctx *CalculateClauseContext) {}

// EnterCalcExpr is called when production calcExpr is entered.
func (s *BaseLEQLParserListener) EnterCalcExpr(ctx *CalcExprContext) {}

// ExitCalcExpr is called when production calcExpr is exited.
func (s *BaseLEQLParserListener) ExitCalcExpr(ctx *CalcExprContext) {}

// EnterCalcFunction is called when production calcFunction is entered.
func (s *BaseLEQLParserListener) EnterCalcFunction(ctx *CalcFunctionContext) {}

// ExitCalcFunction is called when production calcFunction is exited.
func (s *BaseLEQLParserListener) ExitCalcFunction(ctx *CalcFunctionContext) {}

// EnterCalcFunctionWithField is called when production calcFunctionWithField is entered.
func (s *BaseLEQLParserListener) EnterCalcFunctionWithField(ctx *CalcFunctionWithFieldContext) {}

// ExitCalcFunctionWithField is called when production calcFunctionWithField is exited.
func (s *BaseLEQLParserListener) ExitCalcFunctionWithField(ctx *CalcFunctionWithFieldContext) {}

// EnterPercentileFunction is called when production percentileFunction is entered.
func (s *BaseLEQLParserListener) EnterPercentileFunction(ctx *PercentileFunctionContext) {}

// ExitPercentileFunction is called when production percentileFunction is exited.
func (s *BaseLEQLParserListener) ExitPercentileFunction(ctx *PercentileFunctionContext) {}

// EnterSortClause is called when production sortClause is entered.
func (s *BaseLEQLParserListener) EnterSortClause(ctx *SortClauseContext) {}

// ExitSortClause is called when production sortClause is exited.
func (s *BaseLEQLParserListener) ExitSortClause(ctx *SortClauseContext) {}

// EnterSortSpec is called when production sortSpec is entered.
func (s *BaseLEQLParserListener) EnterSortSpec(ctx *SortSpecContext) {}

// ExitSortSpec is called when production sortSpec is exited.
func (s *BaseLEQLParserListener) ExitSortSpec(ctx *SortSpecContext) {}

// EnterSortDirection is called when production sortDirection is entered.
func (s *BaseLEQLParserListener) EnterSortDirection(ctx *SortDirectionContext) {}

// ExitSortDirection is called when production sortDirection is exited.
func (s *BaseLEQLParserListener) ExitSortDirection(ctx *SortDirectionContext) {}

// EnterLimitClause is called when production limitClause is entered.
func (s *BaseLEQLParserListener) EnterLimitClause(ctx *LimitClauseContext) {}

// ExitLimitClause is called when production limitClause is exited.
func (s *BaseLEQLParserListener) ExitLimitClause(ctx *LimitClauseContext) {}

// EnterTimesliceClause is called when production timesliceClause is entered.
func (s *BaseLEQLParserListener) EnterTimesliceClause(ctx *TimesliceClauseContext) {}

// ExitTimesliceClause is called when production timesliceClause is exited.
func (s *BaseLEQLParserListener) ExitTimesliceClause(ctx *TimesliceClauseContext) {}
