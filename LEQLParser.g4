parser grammar LEQLParser;

options { tokenVocab = LEQLLexer; }

// Entry point: LEQL query is a sequence of clauses in a defined order
// All clauses are optional; a bare keyword/regex search has no clauses
query
    : fromClause? selectClause? whereClause? groupbyClause? calculateClause? havingClause? sortClause? limitClause? timesliceClause? EOF
    ;

// FROM clause: from(logset) - specifies the log source
fromClause
    : FROM LPAREN expression RPAREN
    ;

// SELECT clause: select(key1 as alias1, key2 as alias2, ...)
selectClause
    : SELECT LPAREN selectFieldList RPAREN
    ;

selectFieldList
    : selectField (COMMA selectField)*
    ;

selectField
    : fieldName (IDENTIFIER (IDENTIFIER | LEADING_HYPHEN_BARE | NEGATIVE_BARE))?
    ;

// WHERE clause: where(condition) or where(condition, loose)
whereClause
    : WHERE LPAREN expression (COMMA LOOSE)? RPAREN
    ;

// Boolean expressions with AND/OR/NOT, parenthesized grouping, and implicit AND
// Implicit AND: space-separated expressions without explicit AND/OR are implicitly ANDed.
// Precedence (highest first): NOT > AND > implicit-AND > OR
expression
    : LPAREN expression RPAREN                          # parenExpr
    | WHERE LPAREN expression RPAREN                    # nestedWhereExpr
    | NOT expression                                    # notExpr
    | HYPHEN expression                                 # prefixHyphenExpr
    | expression AND expression                         # andExpr
    | expression expression                             # implicitAndExpr
    | expression OR expression                          # orExpr
    | condition                                         # conditionExpr
    | keywordSearch                                     # keywordExpr
    | regexSearch                                       # regexExpr
    ;

// Key-value pair conditions
condition
    : fieldList (comparisonOp | bangOrderingOp) value                      # comparisonCondition
    | fieldList regexMatchOp value                      # regexMatchCondition
    | fieldList stringOp value                          # stringCondition
    | fieldList setOp valueList                         # setCondition
    | fieldList listStringOp valueList                  # listStringCondition
    | fieldList NEQ valueList                           # notEqualListCondition
    | NOT fieldList (comparisonOp | bangOrderingOp) value                  # negatedComparisonCondition
    | NOT fieldList regexMatchOp value                  # negatedRegexMatchCondition
    | NOT fieldList stringOp value                      # negatedStringCondition
    | NOT fieldList setOp valueList                     # negatedSetCondition
    | NOT fieldList listStringOp valueList              # negatedListStringCondition
    | fieldList NOT (comparisonOp | bangOrderingOp) value                  # postfixNegatedComparisonCondition
    | fieldList NOT regexMatchOp value                  # postfixNegatedRegexMatchCondition
    | fieldList NOT stringOp value                      # postfixNegatedStringCondition
    | fieldList NOT setOp valueList                     # postfixNegatedSetCondition
    | fieldList NOT listStringOp valueList              # postfixNegatedListStringCondition
    | fieldList (comparisonOp | bangOrderingOp) nocaseValue                # nocaseCondition
    | fieldList (comparisonOp | bangOrderingOp) ipValue                    # ipCondition
    | fieldList setOp valueList                          # ipSetCondition
    | allFieldList (comparisonOp | bangOrderingOp) value                   # allFieldsComparisonCondition
    | allFieldList (comparisonOp | bangOrderingOp) ipValue                 # allFieldsIpCondition
    | allFieldList setOp valueList                      # allFieldsSetCondition
    | allFieldList stringOp value                        # allFieldsStringCondition
    | allFieldList listStringOp valueList                # allFieldsListStringCondition
    | allFieldList (comparisonOp | bangOrderingOp) nocaseValue              # allFieldsNocaseCondition
    | (IDENTIFIER | KEY_EXISTS | NEGATIVE_BARE)         # fieldExistsCondition
    | NUMBER                                            # numberKeywordCondition
    | VARIABLE                                          # variableCondition
    ;

// Keyword search: bare string or quoted phrase
keywordSearch
    : DOUBLE_STRING                                     # quotedKeyword
    | SINGLE_STRING                                     # singleQuotedKeyword
    | TRIPLE_DOUBLE_STRING                             # tripleDoubleQuotedKeyword
    | TRIPLE_SINGLE_STRING                             # tripleSingleQuotedKeyword
    | ESCAPED_BARE_VALUE                                # escapedKeyword
    | NEGATIVE_BARE                                     # negativeBareKeyword
    | LEADING_HYPHEN_BARE                              # leadingHyphenKeyword
    ;

// Regex search: /pattern/ or /pattern/flags
regexSearch
    : REGEX                                             # regexPattern
    ;

// Field names (single or compound with comma = OR)
fieldList
    : fieldName (COMMA fieldName)*
    ;

// ALL(field1, field2, ...) = AND logic for compound keys. Minimum cardinality
// is checked against the complete typed predicate during extraction.
allFieldList
    : ALL_FUNC LPAREN fieldName (COMMA fieldName)* RPAREN
    ;

// Field name: simple or dotted path, optionally quoted
// Keywords that might also appear as field names are listed explicitly
fieldName
    : IDENTIFIER
    | LEADING_HYPHEN_BARE
    | NEGATIVE_BARE
    | NUMBER
    | DOUBLE_STRING
    | SINGLE_STRING
    | IP_FUNC
    | ALL_FUNC
    | COUNT
    | BYTES
    | MIN
    | MAX
    | SUM
    | SD
    | FROM
    | LOOSE
    ;

// Comparison operators
comparisonOp
    : EQ | NEQ | STRICT_EQ | STRICT_NEQ | GT | GTE | LT | LTE
    ;

// Predicate-local exclusion leaves HAVING's comparison operators unchanged.
bangOrderingOp
    : BANG (GT | GTE | LT | LTE)
    ;

// Regex match operators: =~ (match) and !~ (not match)
regexMatchOp
    : REGEX_EQ | REGEX_NEQ
    ;

// String operators
stringOp
    : CONTAINS_OP | ICONTAINS_OP | STARTS_WITH_OP | ISTARTS_WITH_OP | ENDS_WITH_OP | IENDS_WITH_OP
    ;

// Set operators
setOp
    : IN_OP | IIN_OP
    ;

// List-based string operators
listStringOp
    : CONTAINS_ANY_OP | ICONTAINS_ANY_OP | CONTAINS_ALL_OP | ICONTAINS_ALL_OP
    | STARTS_WITH_ANY_OP | ISTARTS_WITH_ANY_OP
    | ENDS_WITH_ANY_OP | IENDS_WITH_ANY_OP
    ;

// Values
value
    : ESCAPED_BARE_VALUE
    | NEGATIVE_BARE
    | LEADING_HYPHEN_BARE
    | DOUBLE_STRING
    | SINGLE_STRING
    | TRIPLE_SINGLE_STRING
    | TRIPLE_DOUBLE_STRING
    | NUMBER
    | TIME_UNIT
    | REGEX
    | IP_CIDR
    | VARIABLE
    | IDENTIFIER
    ;

// NOCASE(value) wrapper
nocaseValue
    : NOCASE LPAREN value RPAREN
    ;

// IP(cidr) wrapper
ipValue
    : IP_FUNC LPAREN ( IP_CIDR | value ) RPAREN
    ;

// Value list: [v1, v2, ...]
valueList
    : LBRACKET valueListItem (COMMA valueListItem)* RBRACKET
    ;

valueListItem
    : ipValue
    | value
    ;

// GROUPBY clause: groupby(field1, field2, ...)
groupbyClause
    : GROUPBY LPAREN fieldName (COMMA fieldName)* RPAREN
    ;

// HAVING clause: having(calcFunc operator value)
havingClause
    : HAVING LPAREN havingCondition RPAREN
    ;

havingCondition
    : calcFunction comparisonOp value
    | calcFunctionWithField comparisonOp value
    | havingPercentileFunction comparisonOp value
    ;

havingPercentileFunction
    : ( PERCENTILE | PCTL ) LPAREN NUMBER RPAREN COLON fieldName
    ;

// CALCULATE clause: calculate(function) or calculate(function:field)
calculateClause
    : CALCULATE LPAREN calcExpr RPAREN
    ;

calcExpr
    : calcFunction
    | calcFunctionWithField
    | percentileFunction
    ;

calcFunction
    : COUNT | BYTES
    ;

calcFunctionWithField
    : ( SUM | AVERAGE | UNIQUE | MIN | MAX | STANDARDDEVIATION | SD | COUNT | BYTES ) COLON fieldName
    ;

percentileFunction
    : ( PERCENTILE | PCTL ) LPAREN NUMBER RPAREN (COLON fieldName)?
    ;

// SORT clause: sort(asc), sort(desc), sort(asc#key), sort(asc, desc#key)
sortClause
    : SORT LPAREN sortSpec (COMMA sortSpec)* RPAREN
    ;

sortSpec
    : sortDirection (HASH (IDENTIFIER | LEADING_HYPHEN_BARE | NEGATIVE_BARE) | (IDENTIFIER | LEADING_HYPHEN_BARE | NEGATIVE_BARE))?
    ;

sortDirection
    : ASC | ASCENDING | DESC | DESCENDING
    ;

// LIMIT clause: limit(n) or limit(n1, n2)
limitClause
    : LIMIT LPAREN NUMBER (COMMA NUMBER)* RPAREN
    ;

// TIMESLICE clause: timeslice(n) or timeslice(30m)
timesliceClause
    : TIMESLICE LPAREN ( NUMBER | TIME_UNIT ) RPAREN
    ;
