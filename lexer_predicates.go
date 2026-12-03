package leql

import "github.com/antlr4-go/antlr/v4"

// prefixHyphenPosition recognizes a unary hyphen only when it directly
// precedes an expression atom and follows an expression boundary. Hyphens in
// values remain part of a single bare token, preserving reserved-word RHSs.
func (l *LEQLLexer) NextToken() antlr.Token {
	token := l.BaseLexer.NextToken()
	tokenType := token.GetTokenType()
	switch tokenType {
	case LEQLLexerLPAREN:
		insideExpression := len(l.parenExpressionStack) > 0 && l.parenExpressionStack[len(l.parenExpressionStack)-1]
		switch l.previousTokenType {
		case LEQLLexerWHERE, LEQLLexerFROM, LEQLLexerAND, LEQLLexerOR, LEQLLexerNOT, LEQLLexerHYPHEN:
			insideExpression = true
		case LEQLLexerALL_FUNC, LEQLLexerIP_FUNC, LEQLLexerNOCASE, LEQLLexerCOUNT, LEQLLexerPERCENTILE, LEQLLexerPCTL:
			insideExpression = false
		}
		l.parenExpressionStack = append(l.parenExpressionStack, insideExpression)
	case LEQLLexerRPAREN:
		if len(l.parenExpressionStack) > 0 {
			l.parenExpressionStack = l.parenExpressionStack[:len(l.parenExpressionStack)-1]
		}
	}
	l.previousTokenType = tokenType
	l.previousTokenStop = token.GetStop()
	return token
}

func (l *LEQLLexer) Reset() {
	l.BaseLexer.Reset()
	l.resetPreviousToken()
}

func (l *LEQLLexer) SetInputStream(input antlr.CharStream) {
	l.BaseLexer.SetInputStream(input)
	l.resetPreviousToken()
}

func (l *LEQLLexer) resetPreviousToken() {
	l.previousTokenType = 0
	l.previousTokenStop = -1
	l.parenExpressionStack = nil
}

// prefixHyphenPosition recognizes unary hyphens from the preceding lexer
// token, so escaped bare values and identifiers cannot be confused with
// operator-name suffixes.
func (l *LEQLLexer) prefixHyphenPosition() bool {
	input := l.GetInputStream()
	if input.LA(1) != '-' {
		return false
	}
	if r := input.LA(2); r >= '0' && r <= '9' {
		dots := 0
		for i := 3; ; i++ {
			next := input.LA(i)
			if next == '.' {
				dots++
				continue
			}
			if next >= '0' && next <= '9' {
				continue
			}
			break
		}
		if dots < 3 {
			return false
		}
	}
	if isWhitespace(input.LA(2)) || input.LA(2) == antlr.TokenEOF {
		return false
	}
	if l.previousTokenType == LEQLLexerHYPHEN {
		return true
	}
	if l.previousTokenType == LEQLLexerLPAREN {
		return len(l.parenExpressionStack) > 0 && l.parenExpressionStack[len(l.parenExpressionStack)-1]
	}
	if isPrefixExpressionBoundary(l.previousTokenType) {
		return true
	}
	if !isWhitespace(input.LA(-1)) {
		return false
	}
	if len(l.parenExpressionStack) == 0 || !l.parenExpressionStack[len(l.parenExpressionStack)-1] {
		return false
	}
	if isValueOperatorToken(l.previousTokenType) || !canEndExpressionAtom(l.previousTokenType) {
		return false
	}
	return input.Index() > l.previousTokenStop+1
}

func isPrefixExpressionBoundary(tokenType int) bool {
	switch tokenType {
	case LEQLLexerWHERE, LEQLLexerFROM, LEQLLexerAND, LEQLLexerOR, LEQLLexerNOT, LEQLLexerLPAREN:
		return true
	default:
		return false
	}
}

func isValueOperatorToken(tokenType int) bool {
	switch tokenType {
	case LEQLLexerICONTAINS_ALL_OP, LEQLLexerICONTAINS_ANY_OP, LEQLLexerCONTAINS_ALL_OP, LEQLLexerCONTAINS_ANY_OP,
		LEQLLexerISTARTS_WITH_ANY_OP, LEQLLexerSTARTS_WITH_ANY_OP, LEQLLexerIENDS_WITH_ANY_OP, LEQLLexerENDS_WITH_ANY_OP,
		LEQLLexerISTARTS_WITH_OP, LEQLLexerSTARTS_WITH_OP, LEQLLexerIENDS_WITH_OP, LEQLLexerENDS_WITH_OP,
		LEQLLexerICONTAINS_OP, LEQLLexerCONTAINS_OP, LEQLLexerIIN_OP, LEQLLexerIN_OP:
		return true
	default:
		return false
	}
}

func canEndExpressionAtom(tokenType int) bool {
	switch tokenType {
	case LEQLLexerIDENTIFIER, LEQLLexerKEY_EXISTS, LEQLLexerESCAPED_BARE_VALUE,
		LEQLLexerDOUBLE_STRING, LEQLLexerSINGLE_STRING, LEQLLexerTRIPLE_DOUBLE_STRING, LEQLLexerTRIPLE_SINGLE_STRING,
		LEQLLexerREGEX, LEQLLexerNUMBER, LEQLLexerTIME_UNIT, LEQLLexerIP_CIDR, LEQLLexerVARIABLE,
		LEQLLexerNEGATIVE_BARE, LEQLLexerLEADING_HYPHEN_BARE, LEQLLexerRPAREN, LEQLLexerRBRACKET,
		LEQLLexerSTAR, LEQLLexerHASH, LEQLLexerNOCASE, LEQLLexerIP_FUNC, LEQLLexerALL_FUNC,
		LEQLLexerSTANDARDDEVIATION, LEQLLexerPERCENTILE, LEQLLexerAVERAGE, LEQLLexerUNIQUE,
		LEQLLexerCOUNT, LEQLLexerBYTES, LEQLLexerPCTL, LEQLLexerSUM, LEQLLexerMIN, LEQLLexerMAX, LEQLLexerSD,
		LEQLLexerASCENDING, LEQLLexerDESCENDING, LEQLLexerASC, LEQLLexerDESC:
		return true
	default:
		return false
	}
}

func isWhitespace(r int) bool {
	return r == ' ' || r == '\t' || r == '\r' || r == '\n'
}

// A slash after a key can also begin a legacy adjacent regex (key/pattern/).
// Recognize explicit presence at a predicate boundary, keeping ordinary regex
// bodies such as key/pattern/ and key/ pattern / unchanged. Whitespace
// lookahead uses the input stream, so public extraction shares its work budget.
func (l *LEQLLexer) keyPresenceBoundary() bool {
	input := l.GetInputStream()
	i := 1
	for {
		switch input.LA(i) {
		case ' ', '\t', '\r', '\n':
			i++
			continue
		}
		break
	}
	boundary := false
	switch input.LA(i) {
	case antlr.TokenEOF, ')', ',':
		boundary = true
	}
	for _, word := range []string{"AND", "OR"} {
		matches := true
		for j, c := range word {
			r := input.LA(i + j)
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			if r != int(c) {
				matches = false
				break
			}
		}
		if matches {
			switch input.LA(i + len(word)) {
			case ' ', '\t', '\r', '\n', '(':
				boundary = true
			}
		}
	}
	// Explicit key presence takes precedence at expression boundaries. A
	// following slash may belong to a later predicate, regex, IP or clause;
	// scanning the rest of the input would silently swallow Boolean logic.
	return boundary
}

func (l *LEQLLexer) tripleDoubleCloseAhead() bool {
	input := l.GetInputStream()
	return input.LA(1) == '"' && input.LA(2) == '"' && input.LA(3) == '"'
}

func (l *LEQLLexer) tripleSingleCloseAhead() bool {
	input := l.GetInputStream()
	return input.LA(1) == '\'' && input.LA(2) == '\'' && input.LA(3) == '\''
}
