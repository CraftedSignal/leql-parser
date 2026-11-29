package leql

import "github.com/antlr4-go/antlr/v4"

// A slash after a key can also begin a legacy adjacent regex (key/pattern/).
// Recognize explicit presence only at a predicate boundary, keeping ordinary
// regex bodies such as key/pattern/ and key/ pattern / unchanged. Whitespace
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
	if !boundary {
		return false
	}
	// If another unescaped slash can close a legacy regex, retain that lexical
	// interpretation even when the intervening text looks like Boolean syntax.
	// This deliberately leaves some composed presence forms unsupported.
	escaped := false
	for j := 1; ; j++ {
		c := input.LA(j)
		if c == antlr.TokenEOF {
			return true
		}
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' {
			escaped = true
			continue
		}
		if c == '/' {
			return false
		}
	}
}
