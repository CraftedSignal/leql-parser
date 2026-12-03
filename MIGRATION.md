# Condition representation updates

## Variable reference scope

Unquoted variable references outside `where()` now add an `Errors` entry. For
example, `from(source=${log_name})` and `having(count>${limit})` were previously
accepted without a diagnostic. Best-effort conditions, expression structure,
and clause metadata remain available; callers should inspect `Errors` before
using the result. Quoted placeholder text is unaffected.

## Prefix hyphen negation

An unquoted hyphen in expression position is now parsed as unary negation. For
example, `where(-user=admin)` produces the same field and predicate polarity
as `where(NOT user=admin)`. The negation also applies to bare keyword searches,
regex and IP predicates, and parenthesized expressions. Hyphen-prefixed values
remain literals in value position, including `-job-admins`, `--no-sandbox`,
and negative numbers. Quote a field name that begins with a hyphen.

The generated parser adds `PrefixHyphenExpr` and `LeadingHyphenKeyword`
contexts with listener and visitor callbacks, and the lexer adds token kinds
for unary hyphen, negative numeric literals and literal hyphen-prefixed bare
values. New token kinds are appended to preserve existing token numbers. These
generated interface additions are source-breaking for applications that
manually implement the parser's listener or visitor interfaces; those
implementations must add the new callbacks.

## Damaged FROM/WHERE expressions

Structurally damaged FROM/WHERE clauses and syntax damage that cannot be
confidently assigned to a non-source clause retain best-effort flat conditions,
but now set `ExpressionIncomplete` and omit the root `Expression` in extraction
and analysis. Previously a missing Boolean operand could collapse to a smaller
apparently complete expression. Consumers must not reconstruct Boolean meaning
from the remaining conditions when `ExpressionIncomplete` is true. The flag is
additive and omitted from JSON when no source or unattributed syntax damage is
found. Root/inter-clause diagnostics conservatively withhold the expression;
diagnostics confined to unrelated clauses do not. Continue inspecting
`Errors` for all query validity decisions; the marker covers source-clause
structure rather than every diagnostic.

## Unicode bare words

Unquoted operands containing Unicode letters now tokenize like ASCII
identifiers. Queries such as `where(café AND status=crème)` no longer require
quotes around those words; Boolean delimiters and the existing contextual
roles are unchanged. Combining marks are accepted only after a word has
started. Other punctuation still requires quoting or escaping. This parser
support is conservative because Rapid7 does not enumerate every bare-token
character its service accepts.

## Logical operators after NOT

`Condition.LogicalOp` now reports the effective connector between adjacent
conditions in the flat projection, including De Morgan changes from an outer
`NOT`. For example, `where(NOT (a CONTAINS "x" AND b CONTAINS "y"))` gives
the second condition `LogicalOp: "OR"` and `Negated: true`. Previously that
condition retained `LogicalOp: "AND"` even though `Expression` correctly
represented an OR. The nested `Expression` remains authoritative because the
flat condition list cannot preserve all grouping. Consumers that used
`LogicalOp` to recover the authored connector inside a negated group should
use `Expression` for boolean structure instead.

This update aligns unfielded numeric searches with ordinary keyword searches
and distinguishes variable keyphrases from whole-word keyword searches.

| Query | Previous condition shape | Current condition shape |
| --- | --- | --- |
| `where(42)` | `Field: "_keyword"`, `Operator: "search"` | empty `Field`, `Operator: "keyword"`, `Value: "42"` |
| `where(${name})` | `Field: "_variable"`, `Operator: "keyword"` | empty `Field`, `Operator: "keyphrase"`, `Value: "${name}"`, `RHS: {"kind":"variable","value":"${name}"}` |

Numeric spelling, including a leading sign, is preserved in `Value`. Bare
variable placeholders retain their authored text in `Value` and now also carry
typed `OperandVariable` metadata in `RHS`. Consumers that branch on the former
synthetic fields or `search` operator should update their handling.

`keyphrase` is a distinct operator because Rapid7 defines a bare variable as a
keyphrase search, which may match a phrase or part of one anywhere in the logs.
It does not have the whole-word semantics of `keyword`. A quoted placeholder,
such as `where("${name}")`, remains literal keyword text. Field comparisons
using variables are unchanged. See Rapid7's
[variable documentation](https://docs.rapid7.com/insightidr/use-variables-in-queries/).
