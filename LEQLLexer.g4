lexer grammar LEQLLexer;

@structmembers {
	previousTokenType int
	previousTokenStop int
	parenExpressionStack []bool
}

// Clauses (case-insensitive)
SELECT      : [Ss][Ee][Ll][Ee][Cc][Tt] ;
WHERE       : [Ww][Hh][Ee][Rr][Ee] ;
GROUPBY     : [Gg][Rr][Oo][Uu][Pp][Bb][Yy] | [Gg][Rr][Oo][Uu][Pp] '_' [Bb][Yy] ;
HAVING      : [Hh][Aa][Vv][Ii][Nn][Gg] ;
CALCULATE   : [Cc][Aa][Ll][Cc][Uu][Ll][Aa][Tt][Ee] ;
SORT        : [Ss][Oo][Rr][Tt] ;
LIMIT       : [Ll][Ii][Mm][Ii][Tt] ;
TIMESLICE   : [Tt][Ii][Mm][Ee][Ss][Ll][Ii][Cc][Ee] ;
FROM        : [Ff][Rr][Oo][Mm] ;
LOOSE       : [Ll][Oo][Oo][Ss][Ee] ;

// Logical operators (case-insensitive)
AND         : [Aa][Nn][Dd] ;
OR          : [Oo][Rr] ;
NOT         : [Nn][Oo][Tt] ;

// String comparison operators (case-insensitive, with hyphens)
// Order matters: longer tokens must come before shorter ones to avoid ambiguity
ICONTAINS_ALL_OP      : [Ii][Cc][Oo][Nn][Tt][Aa][Ii][Nn][Ss] '-' [Aa][Ll][Ll] ;
ICONTAINS_ANY_OP      : [Ii][Cc][Oo][Nn][Tt][Aa][Ii][Nn][Ss] '-' [Aa][Nn][Yy] ;
CONTAINS_ALL_OP       : [Cc][Oo][Nn][Tt][Aa][Ii][Nn][Ss] '-' [Aa][Ll][Ll] ;
CONTAINS_ANY_OP       : [Cc][Oo][Nn][Tt][Aa][Ii][Nn][Ss] '-' [Aa][Nn][Yy] ;
ISTARTS_WITH_ANY_OP   : [Ii][Ss][Tt][Aa][Rr][Tt][Ss] '-' [Ww][Ii][Tt][Hh] '-' [Aa][Nn][Yy] ;
STARTS_WITH_ANY_OP    : [Ss][Tt][Aa][Rr][Tt][Ss] '-' [Ww][Ii][Tt][Hh] '-' [Aa][Nn][Yy] ;
IENDS_WITH_ANY_OP     : [Ii][Ee][Nn][Dd][Ss] '-' [Ww][Ii][Tt][Hh] '-' [Aa][Nn][Yy] ;
ENDS_WITH_ANY_OP      : [Ee][Nn][Dd][Ss] '-' [Ww][Ii][Tt][Hh] '-' [Aa][Nn][Yy] ;
ISTARTS_WITH_OP       : [Ii][Ss][Tt][Aa][Rr][Tt][Ss] '-' [Ww][Ii][Tt][Hh] ;
STARTS_WITH_OP        : [Ss][Tt][Aa][Rr][Tt][Ss] '-' [Ww][Ii][Tt][Hh] ;
IENDS_WITH_OP         : [Ii][Ee][Nn][Dd][Ss] '-' [Ww][Ii][Tt][Hh] ;
ENDS_WITH_OP          : [Ee][Nn][Dd][Ss] '-' [Ww][Ii][Tt][Hh] ;
ICONTAINS_OP          : [Ii][Cc][Oo][Nn][Tt][Aa][Ii][Nn][Ss] ;
CONTAINS_OP           : [Cc][Oo][Nn][Tt][Aa][Ii][Nn][Ss] ;

// Set operators (case-insensitive) — IIN before IN to avoid prefix match
IIN_OP      : [Ii][Ii][Nn] ;
IN_OP       : [Ii][Nn] ;

// Special functions (case-insensitive)
NOCASE      : [Nn][Oo][Cc][Aa][Ss][Ee] ;
IP_FUNC     : [Ii][Pp] ;
ALL_FUNC    : [Aa][Ll][Ll] ;

// Calculate functions (case-insensitive)
// Longer tokens first to avoid prefix matching
STANDARDDEVIATION : [Ss][Tt][Aa][Nn][Dd][Aa][Rr][Dd][Dd][Ee][Vv][Ii][Aa][Tt][Ii][Oo][Nn] ;
PERCENTILE  : [Pp][Ee][Rr][Cc][Ee][Nn][Tt][Ii][Ll][Ee] ;
AVERAGE     : [Aa][Vv][Ee][Rr][Aa][Gg][Ee] ;
UNIQUE      : [Uu][Nn][Ii][Qq][Uu][Ee] ;
COUNT       : [Cc][Oo][Uu][Nn][Tt] ;
BYTES       : [Bb][Yy][Tt][Ee][Ss] ;
PCTL        : [Pp][Cc][Tt][Ll] ;
SUM         : [Ss][Uu][Mm] ;
MIN         : [Mm][Ii][Nn] ;
MAX         : [Mm][Aa][Xx] ;
SD          : [Ss][Dd] ;

// Sort directions (case-insensitive) — longer first
ASCENDING   : [Aa][Ss][Cc][Ee][Nn][Dd][Ii][Nn][Gg] ;
DESCENDING  : [Dd][Ee][Ss][Cc][Ee][Nn][Dd][Ii][Nn][Gg] ;
ASC         : [Aa][Ss][Cc] ;
DESC        : [Dd][Ee][Ss][Cc] ;

// Multi-char comparison operators (before single-char to avoid prefix issues)
STRICT_NEQ  : '!==' ;
REGEX_NEQ   : '!~' ;
NEQ         : '!=' ;
REGEX_EQ    : '=~' ;
GTE         : '>=' ;
LTE         : '<=' ;
STRICT_EQ   : '==' ;
EQ          : '=' ;
GT          : '>' ;
LT          : '<' ;
BANG        : '!' ;

// Delimiters
LPAREN      : '(' ;
RPAREN      : ')' ;
LBRACKET    : '[' ;
RBRACKET    : ']' ;
COMMA       : ',' ;
COLON       : ':' ;
DOT         : '.' ;
STAR        : '*' ;
HASH        : '#' ;

// IP CIDR notation (must come before REGEX to avoid /mask being lexed as regex start)
IP_CIDR     : DIGIT+ '.' DIGIT+ '.' DIGIT+ '.' DIGIT+ '/' DIGIT+ ;

// Regex literal: /pattern/ or /pattern/i
REGEX       : '/' REGEX_BODY '/' REGEX_FLAGS? ;
fragment REGEX_BODY : ( ~[/\\] | '\\' . )+ ;
fragment REGEX_FLAGS : [imsxU]+ ;

// String literals
TRIPLE_SINGLE_STRING  : '\'\'\'' .*? '\'\'\'' ;
TRIPLE_DOUBLE_STRING  : '"""' .*? '"""' ;
DOUBLE_STRING         : '"' ( ~["\\\r\n] | '\\' . )* '"' ;
SINGLE_STRING         : '\'' ( ~['\\\r\n] | '\\' . )* '\'' ;

// Numbers (integer, float, scientific notation)
NUMBER      : {!(p.GetInputStream().LA(1) == '-' && p.prefixHyphenPosition())}? [+-]? DIGIT+ ('.' DIGIT+)? ([eE] [+-]? DIGIT+)? ;
fragment DIGIT : [0-9] ;

// Time units for timeslice (e.g., 30m, 1h, 7d)
TIME_UNIT   : DIGIT+ [smhd] ;

// Variable references: ${variable_name}
VARIABLE    : '${' (LETTER | DIGIT | '_')+ '}' ;

// Identifiers: field names, including dotted paths (a.b.c) and wildcard (a.*)
// Also allows hyphens in field names and # prefix for log set references
// A leading digit keeps bare values such as 10MB, 2023-01-01 and
// 192.168.1.1 whole; NUMBER, TIME_UNIT and IP_CIDR still win
// when they match the same text.
IDENTIFIER  : (IDENTIFIER_LETTER UNICODE_MARK* | DIGIT | '_' | '#') (IDENTIFIER_LETTER UNICODE_MARK* | DIGIT | '_' | '-')* ('.' (IDENTIFIER_LETTER UNICODE_MARK* | DIGIT | '_' | '-' | '*')+)* ;
fragment LETTER : [a-zA-Z] ;
fragment IDENTIFIER_LETTER : LETTER | [\p{L}] ;
fragment UNICODE_MARK : [\p{M}] ;

// Whitespace
WS          : [ \t\r\n]+ -> skip ;

// At least one escaped special character is required, so ordinary field paths,
// function colons, CIDR and regex tokens keep their existing lexical meaning.
// A drive colon may precede an escaped backslash: C:\\Windows.
ESCAPED_BARE_VALUE : {!p.prefixHyphenPosition()}? BARE_VALUE_CHAR* BARE_ESCAPE (BARE_VALUE_CHAR | BARE_ESCAPE)* ;
fragment BARE_VALUE_CHAR : [a-zA-Z0-9_:.$#@%\-\u0080-\u{10FFFF}] ;
fragment BARE_ESCAPE : '\\' ~[a-zA-Z0-9\r\n] ;

// Explicit key presence is one token so its trailing slash cannot start a
// regex spanning a later Boolean sibling. Appended to retain prior token IDs.
KEY_EXISTS : IDENTIFIER '/' {p.keyPresenceBoundary()}? ;

// Keep an unterminated triple-quoted literal together so its first two quote
// characters cannot be recovered as an empty ordinary keyword string.
UNTERMINATED_TRIPLE_DOUBLE_STRING
    : '"""' ({!p.tripleDoubleCloseAhead()}? .)* EOF
    ;
UNTERMINATED_TRIPLE_SINGLE_STRING
    : '\'\'\'' ({!p.tripleSingleCloseAhead()}? .)* EOF
    ;

// Appended to preserve the public token numbers above. At expression
// boundaries this is unary negation; value rules also accept it literally.
HYPHEN : {p.prefixHyphenPosition()}? '-' ;
// Negative numeric-looking bare terms such as -5MB remain one literal.
NEGATIVE_BARE : {!p.prefixHyphenPosition()}? '-' DIGIT+ ('.' DIGIT+ | '-' DIGIT+)* ([a-zA-Z] [a-zA-Z0-9_-]*)? ('/' DIGIT+)? ;
// Preserve hyphen-prefixed bare RHS values, including reserved words and
// repeated leading hyphens. The unary rule wins only at expression starts.
LEADING_HYPHEN_BARE : {!p.prefixHyphenPosition()}? '-'+ (IDENTIFIER_LETTER UNICODE_MARK* | DIGIT | '_' | '#') (IDENTIFIER_LETTER UNICODE_MARK* | DIGIT | '_' | '-')* ('.' (IDENTIFIER_LETTER UNICODE_MARK* | DIGIT | '_' | '-' | '*')+)* ;
