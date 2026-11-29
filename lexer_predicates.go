package leql

import "github.com/antlr4-go/antlr/v4"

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
