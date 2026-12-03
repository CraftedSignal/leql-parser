package leql

import (
	"strings"

	"github.com/antlr4-go/antlr/v4"
)

// Projection preserves one authored SELECT field and its optional alias.
// Source retains field quoting; Field removes outer quotes using the parser's
// existing field-name convention.
type Projection struct {
	Field  string `json:"field"`
	Source string `json:"source"`
	Alias  string `json:"alias,omitempty"`
}

// SortSpecification preserves an authored sorting criterion. Direction retains
// the accepted spelling (asc/ascending/desc/descending), including case. Target
// is empty when omitted and retains the leading # when explicitly authored.
// No implicit sort target or runtime defaults are inferred.
type SortSpecification struct {
	Direction string `json:"direction"`
	Target    string `json:"target,omitempty"`
}

//go:noinline
func (e *conditionExtractor) visitSelectClause(ctx *SelectClauseContext) {
	e.commands = append(e.commands, "select")
	if ctx == nil || ctx.SelectFieldList() == nil || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		return
	}
	if !e.validateSelectStructure(ctx) {
		return
	}
	var projections []Projection
	for _, field := range ctx.SelectFieldList().AllSelectField() {
		e.budget.step()
		if field.FieldName() == nil {
			return
		}
		identifiers := field.AllIDENTIFIER()
		alias := ""
		if len(identifiers) == 2 {
			if !strings.EqualFold(identifiers[0].GetText(), "as") {
				e.errors = append(e.errors, "expected AS before select alias "+identifiers[1].GetText())
				return
			}
			alias = identifiers[1].GetText()
		} else if len(identifiers) == 1 {
			if !strings.EqualFold(identifiers[0].GetText(), "as") {
				return
			}
			if field.LEADING_HYPHEN_BARE() != nil {
				alias = field.LEADING_HYPHEN_BARE().GetText()
			} else if field.NEGATIVE_BARE() != nil {
				alias = field.NEGATIVE_BARE().GetText()
			} else {
				return
			}
		} else if len(identifiers) != 0 {
			return
		}
		source := field.FieldName().GetText()
		if source == "" {
			return
		}
		e.budget.reserveOutput(1)
		projections = append(projections, Projection{Field: stripQuotes(source), Source: source, Alias: alias})
	}
	e.projections = projections
}

// validateSelectStructure runs at the extraction boundary shared by all public
// extraction and semantic APIs. Inspect authored syntax, not stripped field
// names: preserve quoted stars because their vendor wildcard meaning is unresolved.
func (e *conditionExtractor) validateSelectStructure(ctx *SelectClauseContext) bool {
	valid := true
	if query, ok := ctx.GetParent().(*QueryContext); ok {
		if query.FromClause() != nil {
			e.errors = append(e.errors, "select must be the first clause")
			valid = false
		}
		if query.WhereClause() == nil {
			// SELECT requires a WHERE clause, but keep the independently parsed
			// projection metadata available for best-effort callers.
			e.errors = append(e.errors, "select requires where")
		}
		if query.GroupbyClause() != nil {
			e.errors = append(e.errors, "select cannot be used with groupby")
			valid = false
		}
		if query.CalculateClause() != nil {
			e.errors = append(e.errors, "select cannot be used with calculate")
			valid = false
		}
	}
	for _, field := range ctx.SelectFieldList().AllSelectField() {
		e.budget.step()
		name := field.FieldName()
		if name == nil || (name.IDENTIFIER() == nil && name.LEADING_HYPHEN_BARE() == nil && name.NEGATIVE_BARE() == nil) {
			continue
		}
		source := name.GetText()
		if source == "*" || strings.HasPrefix(source, "*.") || strings.HasSuffix(source, ".*") || strings.Contains(source, ".*.") {
			e.errors = append(e.errors, "select does not support wildcard keys: "+source)
			return false
		}
	}
	return valid
}

//go:noinline
func (e *conditionExtractor) visitSortClause(ctx *SortClauseContext) {
	e.commands = append(e.commands, "sort")
	if ctx == nil || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		return
	}
	var specifications []SortSpecification
	for _, spec := range ctx.AllSortSpec() {
		e.budget.step()
		if spec.SortDirection() == nil {
			return
		}
		direction := spec.SortDirection().GetText()
		switch strings.ToLower(direction) {
		case "asc", "ascending", "desc", "descending":
		default:
			return
		}
		target := ""
		if spec.IDENTIFIER() != nil {
			target = spec.IDENTIFIER().GetText()
		} else if spec.LEADING_HYPHEN_BARE() != nil {
			target = spec.LEADING_HYPHEN_BARE().GetText()
		} else if spec.NEGATIVE_BARE() != nil {
			target = spec.NEGATIVE_BARE().GetText()
		}
		if target != "" {
			if spec.HASH() != nil {
				target = "#" + target
			}
		} else if spec.HASH() != nil {
			return
		}
		e.budget.reserveOutput(1)
		specifications = append(specifications, SortSpecification{Direction: direction, Target: target})
	}
	e.sort = specifications
}

//go:noinline
func (e *conditionExtractor) visitLimitClause(ctx *LimitClauseContext) {
	e.commands = append(e.commands, "limit")
	if ctx == nil || !e.intactAuthoredClause(ctx, ctx.LPAREN(), ctx.RPAREN()) {
		return
	}
	var values []string
	for _, number := range ctx.AllNUMBER() {
		e.budget.step()
		if number.GetSymbol().GetTokenIndex() < 0 {
			return
		}
		e.budget.reserveOutput(1)
		values = append(values, number.GetText())
	}
	e.limitValues = values
}

func cloneProjections(values []Projection, budget *parseBudget) []Projection {
	budget.step()
	if len(values) == 0 {
		return nil
	}
	budget.reserveOutput(len(values))
	return append([]Projection(nil), values...)
}

func cloneSortSpecifications(values []SortSpecification, budget *parseBudget) []SortSpecification {
	budget.step()
	if len(values) == 0 {
		return nil
	}
	budget.reserveOutput(len(values))
	return append([]SortSpecification(nil), values...)
}

// Missing delimiters can produce an empty context without an ErrorNode.
func authoredClauseDelimiters(open, close antlr.TerminalNode) bool {
	return open != nil && close != nil && open.GetSymbol().GetTokenIndex() >= 0 && close.GetSymbol().GetTokenIndex() >= 0
}

// Every clause that publishes structured metadata must have authored
// delimiters and an undamaged token stream, regardless of which API exposes it.
func (e *conditionExtractor) intactAuthoredClause(ctx antlr.ParserRuleContext, open, close antlr.TerminalNode) bool {
	return authoredClauseDelimiters(open, close) && !e.hasRecoveryNode(ctx) && !e.hasLexicalDamage(ctx)
}

// sourceSpan uses the same half-open Unicode code-point offsets as ANTLR input.
type sourceSpan struct{ start, end int }

func (e *conditionExtractor) hasLexicalDamage(ctx antlr.ParserRuleContext) bool {
	if ctx.GetStart() == nil || ctx.GetStop() == nil {
		return true
	}
	start, stop := ctx.GetStart().GetStart(), ctx.GetStop().GetStop()
	// The listener caps diagnostics at 32. This bounded scan charges every span
	// and never rescans authored text, including quoted or Unicode content.
	for _, damage := range e.lexicalDamage {
		e.budget.step()
		if damage.start <= stop && damage.end > start {
			return true
		}
	}
	return false
}

// Only damage contained by a recognized non-source clause can safely be
// excluded from input-filter completeness. Root/inter-clause damage may be
// unparsed filter syntax. Offsets are half-open Unicode code-point spans.
func (e *conditionExtractor) hasUnattributedLexicalDamage(query IQueryContext) bool {
	for _, damage := range e.lexicalDamage {
		e.budget.step()
		owned := false
		if query != nil {
			for _, child := range query.GetChildren() {
				e.budget.step()
				switch child.(type) {
				case *SelectClauseContext, *GroupbyClauseContext, *CalculateClauseContext, *HavingClauseContext, *SortClauseContext, *LimitClauseContext, *TimesliceClauseContext:
					clause := child.(antlr.ParserRuleContext)
					if clause.GetStart() != nil && clause.GetStop() != nil && damage.start >= clause.GetStart().GetStart() && damage.end <= clause.GetStop().GetStop()+1 {
						owned = true
					}
				}
				if owned {
					break
				}
			}
		}
		if !owned {
			return true
		}
	}
	return false
}
