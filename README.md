# LEQL parser

The parser extracts conditions and boolean structure from LEQL queries. See
[PARSING_LIMITS.md](PARSING_LIMITS.md) for cooperative limits and cancellation.

## FROM source metadata

`ParseResult.From` and `SemanticQuery.From` preserve the predicates authored in
the `from(...)` source-selection clause separately from `where(...)`. Their
`Conditions` and `Expression` describe only the source clause; condition
indexes in that expression are local to the accompanying source conditions.
The legacy top-level `Conditions` and `Expression` continue to include both
`from(...)` and `where(...)` predicates in their existing combined form. A
damaged `from(...)` clause does not publish partial source metadata, while an
intact `from(...)` remains available when only `where(...)` is damaged. This
records authored structure without interpreting source predicates as a
particular log-set or event-type contract.
For condition-shape changes, see [MIGRATION.md](MIGRATION.md).

## Variable reference scope

Rapid7 supports variable references inside `where()`. References in other
clauses, such as `from(source=${log_name})` or `having(count>${limit})`, now
produce a diagnostic while preserving best-effort clause and predicate data.
Within WHERE, a variable used as the value of `<`, `<=`, `>`, or `>=` also
produces a diagnostic. Quoted text such as `"${log_name}"` remains a literal.
These checks do not resolve variables, infer runtime types, or validate every
operator-specific restriction.
See [Rapid7’s variable limitations](https://docs.rapid7.com/insightidr/use-variables-in-queries/#limitations).

## Incomplete input-filter structure

`ParseResult` and `SemanticQuery` expose `ExpressionIncomplete` (JSON:
`expression_incomplete`, omitted when false). If a parsed `from(...)` or
`where(...)` clause has discarded lexer text, a parser recovery diagnostic
owned by that clause, recovery nodes, or missing authored delimiters, this
flag is true and the entire `Expression` is omitted. Parser diagnostics at
the query root and lexer/boundary damage outside recognized non-source clauses
also set the flag: unparsed text might be an unfinished filter continuation. For example,
`where(status=200 OR ) sort(desc)` retains the best-effort `status` condition,
diagnostics and sorting metadata, but does not publish `status=200` as the
complete Boolean filter. Damage in either source clause withholds the combined
FROM/WHERE expression. Flat conditions, loose-WHERE provenance and commands
remain best-effort recovery metadata.

Analysis preserves this marker and never rebuilds an incomplete expression
from flat conditions, including after a JSON roundtrip. Legacy/manual results
without the marker retain the existing fallback. Valid input keeps its existing
JSON shape. Errors in independent clauses and semantic operand diagnostics do
not by themselves make the input-filter structure incomplete.

Only parser diagnostics owned by a recognized non-source clause and lexical
damage fully contained in such a clause are excluded from this marker. For
example, `where(status=200) sort(desc@ )` retains its intact filter expression,
but `where(status=200) trailing` and `where(status=200) @` withhold it.
This remains a structural marker rather than a general query-validity check.
Always inspect `Errors`; a false marker is not a validity guarantee. Cancellation and resource rejection still return failure
without partial conditions or expressions.

`ParseResult` and `SemanticQuery` also expose `SyntaxDiagnostics` (JSON:
`syntax_diagnostics`, omitted when empty). Each record preserves an error
callback from the native lexer or parser, with its kind, message, and 1-based
line and decoded-rune column. These records exclude extraction and semantic
validation messages that also appear in `Errors`. An empty diagnostics slice
does not establish that a query is valid or complete; always inspect `Errors`
and the completeness metadata for the question being answered.

### Prefix hyphen negation

Rapid7 InsightOps documents a leading hyphen before an expression, string,
key-value pair, regex, or IP predicate as negation. A hyphen immediately before
a scalar number remains part of that number; an IPv4 dotted term is treated as
an IP expression. This parser accepts the expression form
as unary negation: `where(-user=admin)`, `where(-error)`, and
`where(-/error/i)` preserve the same condition shape as `NOT` with its negated
polarity. Negation applies to the complete following expression, including a
parenthesized group.

The operator is recognized in expression position. Hyphens in values remain
literal, so `group CONTAINS -job-admins`, `status=-5`, and
`args=--no-sandbox` retain their RHS text. Quote a field whose name starts
with a hyphen, for example `where("-user"=admin)`.

## Scoped known-field parsing

Bare words keep keyword-search meaning by default, including dotted words such
as `evil.exe`. Callers with trusted schema knowledge can opt in per call:

```go
result := leql.ExtractConditionsWithOptions(query, leql.Options{
    KnownFields: []string{"process.name", "process.parent_name", "ParentImage"},
})
```

Known names match case-insensitively and are copied into a bounded per-call set.
A matching bare identifier becomes a field-presence predicate. A direct implicit
pair such as `process.name /ok$/i` becomes one fielded regex predicate. The parser
keeps its flags, negation, boolean grouping and loose-WHERE provenance. Unknown
or quoted words never acquire that shorthand. An intervening `AND`/`OR`,
parenthesis or `NOT` prevents pairing; surrounding AND terms retain their order
and boolean structure.

`ExtractConditionsContextWithOptions`, `AnalyzeQueryWithOptions` and
`AnalyzeQueryContextWithOptions` expose the same scoped behavior. Zero options
leave the existing APIs unchanged. Option processing shares the parse's
cancellation, work and output budgets: at most 4,096 supplied names and 128 KiB
of cumulative name bytes are accepted, before normalization or set allocation.
Names also consume output items, leaving the remainder for extraction and
semantic conversion. Rejection and cancellation return errors without partial
conditions; these checks do not add a hard ANTLR preemption guarantee.

## Explicit key presence

Rapid7 documents `obj.field1/` as a nested-key presence check. Unambiguous
forms now produce `Field: "obj.field1"`, `Operator: "exists"`, with no RHS,
without requiring KnownFields options. NOT, grouping and loose-WHERE scope
are preserved. Existing unquoted dotted paths, numeric array segments and
wildcard segments retain their authored spelling. Quoted or escaped field
paths with a trailing slash are not added by this support.

A slash immediately after a key at a Boolean or grouping boundary takes
precedence as key presence. For example, `where(obj.field1/ AND obj.field2/)`
checks both keys, and a following regex, quoted slash, or IP subnet does not
change the first condition. This corrects earlier releases that interpreted
some such queries as an adjacent regex. To request the previous ambiguous regex
meaning explicitly, write a separated keyword and regex, such as
`where("obj.field1" AND / AND obj.field2/)`, or use an explicit field comparison,
`where(obj.field1 =~ / AND obj.field2/)`. Unambiguous adjacent regex shorthand
such as `obj.field1/pattern/` retains its existing interpretation.
See Rapid7's [key expressions](https://docs.rapid7.com/insightidr/components-for-building-a-query/#key-expressions).

## Compound string predicates

Rapid7 defines `ALL(key1,key2)` as AND over compound keys. Positive scalar and
list string operators accept this form, for example
`where(ALL(user,owner) ICONTAINS "admin")` and
`where(ALL(user,owner) CONTAINS-ANY ["admin","root"])`.
Each field retains its typed operand and case flag. An explicit outer
`NOT (ALL(...) ...)` negates the complete conjunction using Boolean rules;
it is not equivalent to requiring every field's predicate to fail.
IP wrappers also accept ALL keys, such as `ALL(source_address,destination_address) = IP(10.0.0.0/8)`,
which preserves the conjunction of the two CIDR predicates and their typed operands.
ALL requires at least two keys. A completed singleton such as
`where(ALL(user)="admin")` returns the stable error `ALL requires at least two keys`,
sets `AllKeyCardinalityRejected` (`all_key_cardinality_rejected` in JSON), and
withholds the authoritative input-filter expression. This fact is emitted only
for a complete authored ALL predicate; recovered syntax retains its native
parser diagnostics. It describes the parser's bounded source constraint, not
backend execution behavior.
Postfix `ALL(...) NOT ...` forms remain unsupported because their distribution
is not established here. Existing comma-key OR and ALL-key IN behavior is
unchanged. See Rapid7's [compound-key rule](https://docs.rapid7.com/insightidr/components-for-building-a-query/#compound-keys).

## Triple-quoted keyword searches

Rapid7 documents triple-single and triple-double quotes for keyword searches
that need to contain both quote styles. For example,
`where("""don’t stop “the thing” /y""")` and
`where('''don’t stop “the thing” /y''')` each produce one keyword condition.
Text inside the delimiters is preserved as authored, including Unicode,
backslashes and Boolean-looking words such as `AND` or `OR`; those words do not
split the keyword search. See the Rapid7
[release note](https://docs.rapid7.com/release-notes/insightidr/20210908/).

## Typed comparison operands

Predicate comparisons also accept `!>`, `!>=`, `!<` and `!<=`. They retain
the positive ordering operator with `Negated: true`; surrounding NOT toggles
that leaf polarity. Comma keys remain OR and ALL keys remain AND; outer NOT
inverts the connective and each leaf. HAVING does not accept these bang forms.
This representation does not assert inverse-inequality missing/null semantics.

Unambiguous bare-key RHS operands in `<`, `>`, `<=` and `>=` comparisons carry
`OperandField`,
as documented in Rapid7's [Tips and Tricks comparison table](https://docs.rapid7.com/insightidr/tips-and-tricks-for-building-queries/).
Numeric RHS operands keep `OperandNumber`; quoted operands keep `OperandString`.
Digit-leading or sign-followed-digit bare text (such as `100bytes`, `10MB`,
`100ms` and `-10MB`) retains its existing lexical role. The grammar admits these
as identifiers too, so this narrow correction does not universally resolve
digit-leading key names versus values.
The existing `==`/`!==` key-comparison rules and ordinary `=` literal handling
are unchanged. Legacy condition fields, value text and provenance helpers keep
their existing contract. This metadata describes source roles, not backend value
types, coercion, missing/null behavior or query execution. Rapid7's separate
[Components table](https://docs.rapid7.com/insightidr/components-for-building-a-query/)
describes ordering using numeric examples; this narrow bare-key role follows the
explicit key examples in Tips rather than expanding quoted or numeric key roles.

## Escaped bare strings

Rapid7's documented `where(path=C:\\Windows)` form is accepted alongside
`where(path="C:\Windows")`. Bare strings decode a backslash before punctuation,
whitespace or another backslash. Escaped delimiters remain part of the value,
including inside lists and wrappers. Separate neighboring expressions with
unescaped whitespace; glued regexes, quotes or groups are reported as errors.
The documented bare-name regex shorthand (`obj.field1/pattern/`) is an
exception; a comparison value followed by a regex (`a=foo/bar/`) is not.
Their typed RHS is `OperandString`, not a
field reference, number, regex or CIDR. The generated lexer token retains the
authored escaped text; extracted values contain the decoded string, following
the existing string-operand API.

An undoubled `C:\Windows` is not a bare-string escape. Use a doubled backslash or a quoted value. Quoted strings keep their
existing quote-stripping behavior. See Rapid7's
[Special characters](https://docs.rapid7.com/insightidr/components-for-building-a-query/#special-characters)
examples.

## Unicode bare words

Unquoted operands containing Unicode letters now use the same token roles as
their ASCII equivalents in keyword searches, field names, and comparison
values. For example, `where(café AND status=crème)` preserves `AND` as the
Boolean delimiter, treats `café` as a keyword search, and returns `crème` as a
string RHS. Unicode combining marks may continue a word. ASCII punctuation
outside the existing identifier characters is not accepted as part of an
unescaped bare word; quote or escape values that need special characters.

Rapid7 documents bare keyword boundaries but does not enumerate every Unicode
letter or mark accepted by its service. The parser therefore admits Unicode
letters and continuation marks as a conservative extension; this is not a
claim of exhaustive service-token compatibility. See Rapid7's
[query components](https://docs.rapid7.com/insightidr/components-for-building-a-query/).

## Query corpus

Collected Rapid7 documentation and community queries, Sigma-derived LEQL
examples, and focused regression tests exercise comparisons, Boolean
precedence, negation, regex and IP operands, typed values, known-field
shorthand, aggregation, and malformed-input boundaries. Generated template
rows are not counted as real-world corpus coverage.
The collected and Sigma-derived corpus tests reject unexpected parse errors;
two intentionally invalid `select` combinations require specific diagnostics.
These gates check parsing and basic output presence, not full semantic equivalence.

### Calculation metadata

`ComputedFields["calculate"]` retains the normalized calculation expression.
Aliases normalize to `avg(field)`, `distinct_count(field)`, `stddev(field)`, and
`percentile(field,N)`. Count and bytes retain their optional field arguments;
percentile without a field is `percentile(N)`. Percentile numeric arguments keep
their authored precision and exponent spelling. These strings describe parsed
syntax; accepting a grammar-supported form does not validate vendor runtime
constraints or execute the calculation.

`Having` separately describes a post-aggregation group predicate: its normalized
function name, optional field, comparison operator, and typed right-hand operand.
For percentile predicates, `function` retains the normalized percentile argument
as `percentile(N)`. HAVING percentile syntax requires an explicit `:key` and
accepts both `percentile(N):key` and `pctl(N):key`.
It is not included in `Conditions` or `Expression`, which describe input-event
filters. As with calculations, this records parsed syntax and does not establish
that every accepted combination can be executed by a particular server. Rapid7
requires a `calculate(function:key)` clause when `having()` uses a field
calculation; field-qualified HAVING without `calculate()` produces an error and
withholds the HAVING metadata. See the [HAVING calculation syntax](https://docs.rapid7.com/insightidr/components-for-building-a-query/).
For `groupby`, `calculate`, `having`, and `timeslice`, discarded lexer text,
recovered syntax, or a missing delimiter retains diagnostics but omits that
clause's structured metadata. Independently intact clauses continue to
extract normally.

### Groupby field limit

Rapid7 documents up to five fields in a LEQL `groupby()` query. More than five
authored field arguments produce one diagnostic in `Errors`; all parsed fields,
event predicates, and calculation metadata remain available as best-effort
output. Quoted commas are part of a field name, not extra arguments. This
validation does not predict whether the vendor server rejects or ignores an
unsupported query.

### Projection, sorting, and limit metadata

Both extraction and analysis expose `Projections`, `Sort`, and `LimitValues` in
source order (`projections`, `sort`, and `limit_values` in JSON). Projections
retain the field name, authored field `Source` (including quotes), and optional
`Alias`. Sort criteria retain the authored direction spelling and case:
`asc`/`ascending` mean ascending and `desc`/`descending` mean descending. An
explicit `Target` retains its leading `#`, so `desc#key` remains distinct from
the accepted `desc key` syntax. Omitted targets remain empty.

`LimitValues` preserves every authored numeric token exactly, including signs,
decimals, and exponents. For example, `limit(100,20)` retains two entries rather
than reducing them to a single event limit. The parser does not apply runtime
defaults, repeat missing dimensions, clamp limits, or infer target behavior.
These fields describe accepted syntax; they do not certify that every accepted
combination is supported by Rapid7. Existing conditions and command lists are
retained. Absent clauses omit their metadata, and recovered malformed clauses
(including discarded lexer text or a SELECT alias without `AS`) do not publish
partial arguments. Lexer damage is attributed using source positions, preserving
metadata from neighboring valid clauses and the original diagnostics. Exceeding
the existing syntax-error budget returns a failure without partial metadata.
Analysis owns independent copies of all three slices.

SELECT validation is shared by extraction and analysis. `select()` must be the
first clause and cannot accompany `groupby()` or `calculate()`. Unquoted
wildcard path segments such as `a.*` and `a.*.b` are rejected. These violations
produce `Errors` and omit projections, while independently valid clauses still
extract normally. Repeated or reordered clauses and non-key expressions remain
syntax errors. Callers must inspect `Errors` before treating a result as valid.

Validation uses authored field tokens: quoted stars retain their authored literal
metadata because their vendor wildcard meaning is unresolved.
Rapid7 documents whole `*` path segments as wildcards; embedded stars such as
`a.field*` retain the existing literal metadata because their wildcard meaning
is not established by that documentation. The parser cannot determine whether a
key references a parent array or object without event/schema information, nor
whether the query runs in the updated query bar. Those documented runtime
restrictions are not validated here.

Rapid7 documents [SELECT order, aliases, and multidimensional limits](https://docs.rapid7.com/insightidr/components-for-building-a-query/)
and [sorting directions and `#key`](https://docs.rapid7.com/insightidr/search-your-logs/).

### Timeslice metadata

`Timeslice` preserves the authored argument and distinguishes a unitless count
from a duration such as `30m`. Rapid7 documents unitless counts from 1 through
200 inclusive; fractional or out-of-range values produce a diagnostic while keeping their
exact text. Validation uses exact decimal values, including exponent notation: whole-valued
forms such as `1.0`, `1.5e1`, and `150e-1` are retained, while `1.5` is rejected.
Duration syntax is preserved without inventing a count bound or rounding policy.

`GetEventTypeFromConditions` conservatively infers a known Windows/Sysmon type
from the complete `ParseResult.Expression`: an AND may require a positive
literal EventID/EventCode constraint, while every OR arm must require the same
single ID. Negated, loose, regex, field-reference and unresolved operands do not
establish a type. Conflicting IDs, parse errors, incomplete/malformed trees, or
bounded inference limits return an empty string; this helper is not a runtime
query evaluator and does not resolve coercions or prove contradictions. Typed
RHS and list/OR alternatives are inspected rather than selecting a flattened
`Value`. Legacy results without an expression are supported only for a single
unambiguous condition. Caller-built trees must reference every condition once;
shared nodes, cycles, depth above 64, more than 4096 structural/operand items, or
more than 128 KiB of inspected condition metadata fail closed.

This follows Rapid7's documented [Boolean precedence and IN-as-OR semantics](https://docs.rapid7.com/insightidr/components-for-building-a-query/).

## Building and testing

Bare `make` and `make build` compile the root parser and nested generated-corpus
modules without running tests or the generator. Bare `make` previously ran the
root race suite; explicit `make test` and `make all` preserve that test behavior.
Compiling the nested tool does not run its tests or replace its separate CI checks.

### Native corpus inventory report

The frozen inventory covers every occurrence in `testdata/corpus.json` (735, 717 distinct inputs), `testdata/rapid7_docs_corpus.json` (269, 267 distinct), and `testdata/scraped_queries.json` (275, 262 distinct). These sources overlap: 1,279 occurrences represent 730 distinct exact inputs. The mixed corpus includes synthetic examples and modified copies; most upstream versions are unpinned. Entry 419 is a synthetic simplified KeyCDN derivative. Scraped entry 151 is restored from the pinned Rapid7 KeyCDN pack at `/searches/15/query`, using JSON decoding of the vendored source bytes. The historical importer is absent; the prior malformed record is preserved separately as a negative control outside the inventory. See `testdata/keycdn_source_provenance.json` for source and input identity details. All classifications and provenance remain unresolved; the seven documentation exclusions and scraped entries 5, 151 and 235 remain visible. Generated Sigma conversions and generated stress corpora are separate and excluded.

Each occurrence runs through `ExtractConditions` and `AnalyzeQuery`; the JSONL retains each complete native result. A clean grammar parse checks original input through the grammar's EOF and lexer/parser error listeners, but does not establish vendor semantics. Independent per-input correctness is unverified. Inventory integrity checks exact source hashes, occurrence/API cells, and internal failures; a passing inventory gate is not a support claim. Strict readiness remains failing until diagnostics, classification, provenance and independent expectations are resolved. Existing authored corpus assertions remain separate.

To reproduce, use the verifier from parser-testkit at `6de9bad1efe5ab5aa4bea1d77b634c13bfed27d6`:

```sh
mkdir -p compatibility
GOWORK=off GOFLAGS=-mod=readonly LEQL_COMPATIBILITY_RESULTS=compatibility/results.jsonl go test -run '^TestCompatibilityReport$' -count=1 .
python3 /path/to/parser-testkit/scripts/compatibility_report.py --root . --manifest .github/real-query-corpus.json --results compatibility/results.jsonl --output compatibility/report.json --revision "$(git rev-parse HEAD)" --gate inventory
```

Use `--gate strict` to assess readiness; it currently fails.
