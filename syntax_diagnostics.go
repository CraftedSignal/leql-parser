package leql

// SyntaxDiagnosticKind identifies the native parser component that reported a
// syntax diagnostic.
type SyntaxDiagnosticKind string

const (
	// SyntaxDiagnosticLexer marks a diagnostic reported by the native lexer.
	SyntaxDiagnosticLexer SyntaxDiagnosticKind = "lexer"
	// SyntaxDiagnosticParser marks a diagnostic reported by the native parser.
	SyntaxDiagnosticParser SyntaxDiagnosticKind = "parser"
)

// SyntaxDiagnostic preserves one native lexer or parser error-listener
// callback. Coordinates are 1-based; columns count decoded runes.
type SyntaxDiagnostic struct {
	Kind    SyntaxDiagnosticKind `json:"kind"`
	Line    int                  `json:"line"`
	Column  int                  `json:"column"`
	Message string               `json:"message"`
}

func cloneSyntaxDiagnostics(values []SyntaxDiagnostic, budget *parseBudget) []SyntaxDiagnostic {
	budget.step()
	if len(values) == 0 {
		return nil
	}
	budget.reserveOutput(len(values))
	out := make([]SyntaxDiagnostic, len(values))
	copy(out, values)
	return out
}

func mergeSyntaxDiagnostics(lexer, parser []SyntaxDiagnostic, budget *parseBudget) []SyntaxDiagnostic {
	budget.step()
	total := len(lexer) + len(parser)
	if total == 0 {
		return nil
	}
	budget.reserveOutput(total)
	out := make([]SyntaxDiagnostic, 0, total)
	out = append(out, lexer...)
	out = append(out, parser...)
	return out
}
