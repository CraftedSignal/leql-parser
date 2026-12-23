// Code generated from LEQLParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package leql // LEQLParser
import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type LEQLParser struct {
	*antlr.BaseParser
}

var LEQLParserParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func leqlparserParserInit() {
	staticData := &LEQLParserParserStaticData
	staticData.LiteralNames = []string{
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "'!=='", "'!~'",
		"'!='", "'=~'", "'>='", "'<='", "'=='", "'='", "'>'", "'<'", "'!'",
		"'('", "')'", "'['", "']'", "','", "':'", "'.'", "'*'", "'#'",
	}
	staticData.SymbolicNames = []string{
		"", "SELECT", "WHERE", "GROUPBY", "HAVING", "CALCULATE", "SORT", "LIMIT",
		"TIMESLICE", "FROM", "LOOSE", "AND", "OR", "NOT", "ICONTAINS_ALL_OP",
		"ICONTAINS_ANY_OP", "CONTAINS_ALL_OP", "CONTAINS_ANY_OP", "ISTARTS_WITH_ANY_OP",
		"STARTS_WITH_ANY_OP", "IENDS_WITH_ANY_OP", "ENDS_WITH_ANY_OP", "ISTARTS_WITH_OP",
		"STARTS_WITH_OP", "IENDS_WITH_OP", "ENDS_WITH_OP", "ICONTAINS_OP", "CONTAINS_OP",
		"IIN_OP", "IN_OP", "NOCASE", "IP_FUNC", "ALL_FUNC", "STANDARDDEVIATION",
		"PERCENTILE", "AVERAGE", "UNIQUE", "COUNT", "BYTES", "PCTL", "SUM",
		"MIN", "MAX", "SD", "ASCENDING", "DESCENDING", "ASC", "DESC", "STRICT_NEQ",
		"REGEX_NEQ", "NEQ", "REGEX_EQ", "GTE", "LTE", "STRICT_EQ", "EQ", "GT",
		"LT", "BANG", "LPAREN", "RPAREN", "LBRACKET", "RBRACKET", "COMMA", "COLON",
		"DOT", "STAR", "HASH", "IP_CIDR", "REGEX", "TRIPLE_SINGLE_STRING", "TRIPLE_DOUBLE_STRING",
		"DOUBLE_STRING", "SINGLE_STRING", "NUMBER", "TIME_UNIT", "VARIABLE",
		"IDENTIFIER", "WS", "ESCAPED_BARE_VALUE", "KEY_EXISTS", "UNTERMINATED_TRIPLE_DOUBLE_STRING",
		"UNTERMINATED_TRIPLE_SINGLE_STRING", "HYPHEN", "NEGATIVE_BARE", "LEADING_HYPHEN_BARE",
	}
	staticData.RuleNames = []string{
		"query", "fromClause", "selectClause", "selectFieldList", "selectField",
		"whereClause", "expression", "condition", "keywordSearch", "regexSearch",
		"fieldList", "allFieldList", "fieldName", "comparisonOp", "bangOrderingOp",
		"regexMatchOp", "stringOp", "setOp", "listStringOp", "value", "nocaseValue",
		"ipValue", "valueList", "valueListItem", "groupbyClause", "havingClause",
		"havingCondition", "havingPercentileFunction", "calculateClause", "calcExpr",
		"calcFunction", "calcFunctionWithField", "percentileFunction", "sortClause",
		"sortSpec", "sortDirection", "limitClause", "timesliceClause",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 85, 486, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2, 4, 7,
		4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2, 10, 7,
		10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15, 7, 15,
		2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7, 20, 2,
		21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 2, 24, 7, 24, 2, 25, 7, 25, 2, 26,
		7, 26, 2, 27, 7, 27, 2, 28, 7, 28, 2, 29, 7, 29, 2, 30, 7, 30, 2, 31, 7,
		31, 2, 32, 7, 32, 2, 33, 7, 33, 2, 34, 7, 34, 2, 35, 7, 35, 2, 36, 7, 36,
		2, 37, 7, 37, 1, 0, 3, 0, 78, 8, 0, 1, 0, 3, 0, 81, 8, 0, 1, 0, 3, 0, 84,
		8, 0, 1, 0, 3, 0, 87, 8, 0, 1, 0, 3, 0, 90, 8, 0, 1, 0, 3, 0, 93, 8, 0,
		1, 0, 3, 0, 96, 8, 0, 1, 0, 3, 0, 99, 8, 0, 1, 0, 3, 0, 102, 8, 0, 1, 0,
		1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 3,
		1, 3, 1, 3, 5, 3, 119, 8, 3, 10, 3, 12, 3, 122, 9, 3, 1, 4, 1, 4, 1, 4,
		3, 4, 127, 8, 4, 1, 5, 1, 5, 1, 5, 1, 5, 1, 5, 3, 5, 134, 8, 5, 1, 5, 1,
		5, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 1,
		6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 6, 3, 6, 155, 8, 6, 1, 6, 1, 6, 1, 6, 1,
		6, 1, 6, 1, 6, 1, 6, 1, 6, 5, 6, 165, 8, 6, 10, 6, 12, 6, 168, 9, 6, 1,
		7, 1, 7, 1, 7, 3, 7, 173, 8, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 3, 7, 201, 8, 7, 1, 7, 1,
		7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 3, 7, 229, 8, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 1, 7, 1, 7, 1, 7, 1, 7, 3, 7, 256, 8, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 3, 7, 263, 8, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1,
		7, 3, 7, 274, 8, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 3, 7, 281, 8, 7, 1, 7,
		1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7,
		1, 7, 1, 7, 1, 7, 1, 7, 3, 7, 300, 8, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7,
		3, 7, 307, 8, 7, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 3, 8, 316, 8,
		8, 1, 9, 1, 9, 1, 10, 1, 10, 1, 10, 5, 10, 323, 8, 10, 10, 10, 12, 10,
		326, 9, 10, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 5, 11, 335,
		8, 11, 10, 11, 12, 11, 338, 9, 11, 1, 11, 1, 11, 1, 12, 1, 12, 1, 13, 1,
		13, 1, 14, 1, 14, 1, 14, 1, 15, 1, 15, 1, 16, 1, 16, 1, 17, 1, 17, 1, 18,
		1, 18, 1, 19, 1, 19, 1, 20, 1, 20, 1, 20, 1, 20, 1, 20, 1, 21, 1, 21, 1,
		21, 1, 21, 3, 21, 368, 8, 21, 1, 21, 1, 21, 1, 22, 1, 22, 1, 22, 1, 22,
		5, 22, 376, 8, 22, 10, 22, 12, 22, 379, 9, 22, 1, 22, 1, 22, 1, 23, 1,
		23, 3, 23, 385, 8, 23, 1, 24, 1, 24, 1, 24, 1, 24, 1, 24, 5, 24, 392, 8,
		24, 10, 24, 12, 24, 395, 9, 24, 1, 24, 1, 24, 1, 25, 1, 25, 1, 25, 1, 25,
		1, 25, 1, 26, 1, 26, 1, 26, 1, 26, 1, 26, 1, 26, 1, 26, 1, 26, 1, 26, 1,
		26, 1, 26, 1, 26, 3, 26, 416, 8, 26, 1, 27, 1, 27, 1, 27, 1, 27, 1, 27,
		1, 27, 1, 27, 1, 28, 1, 28, 1, 28, 1, 28, 1, 28, 1, 29, 1, 29, 1, 29, 3,
		29, 433, 8, 29, 1, 30, 1, 30, 1, 31, 1, 31, 1, 31, 1, 31, 1, 32, 1, 32,
		1, 32, 1, 32, 1, 32, 1, 32, 3, 32, 447, 8, 32, 1, 33, 1, 33, 1, 33, 1,
		33, 1, 33, 5, 33, 454, 8, 33, 10, 33, 12, 33, 457, 9, 33, 1, 33, 1, 33,
		1, 34, 1, 34, 1, 34, 1, 34, 3, 34, 465, 8, 34, 1, 35, 1, 35, 1, 36, 1,
		36, 1, 36, 1, 36, 1, 36, 5, 36, 474, 8, 36, 10, 36, 12, 36, 477, 9, 36,
		1, 36, 1, 36, 1, 37, 1, 37, 1, 37, 1, 37, 1, 37, 1, 37, 0, 1, 12, 38, 0,
		2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 36, 38,
		40, 42, 44, 46, 48, 50, 52, 54, 56, 58, 60, 62, 64, 66, 68, 70, 72, 74,
		0, 15, 2, 0, 77, 77, 84, 85, 3, 0, 77, 77, 80, 80, 84, 84, 7, 0, 9, 10,
		31, 32, 37, 38, 40, 43, 72, 74, 77, 77, 84, 85, 3, 0, 48, 48, 50, 50, 52,
		57, 2, 0, 52, 53, 56, 57, 2, 0, 49, 49, 51, 51, 1, 0, 22, 27, 1, 0, 28,
		29, 1, 0, 14, 21, 3, 0, 68, 77, 79, 79, 84, 85, 2, 0, 34, 34, 39, 39, 1,
		0, 37, 38, 3, 0, 33, 33, 35, 38, 40, 43, 1, 0, 44, 47, 1, 0, 74, 75, 524,
		0, 77, 1, 0, 0, 0, 2, 105, 1, 0, 0, 0, 4, 110, 1, 0, 0, 0, 6, 115, 1, 0,
		0, 0, 8, 123, 1, 0, 0, 0, 10, 128, 1, 0, 0, 0, 12, 154, 1, 0, 0, 0, 14,
		306, 1, 0, 0, 0, 16, 315, 1, 0, 0, 0, 18, 317, 1, 0, 0, 0, 20, 319, 1,
		0, 0, 0, 22, 327, 1, 0, 0, 0, 24, 341, 1, 0, 0, 0, 26, 343, 1, 0, 0, 0,
		28, 345, 1, 0, 0, 0, 30, 348, 1, 0, 0, 0, 32, 350, 1, 0, 0, 0, 34, 352,
		1, 0, 0, 0, 36, 354, 1, 0, 0, 0, 38, 356, 1, 0, 0, 0, 40, 358, 1, 0, 0,
		0, 42, 363, 1, 0, 0, 0, 44, 371, 1, 0, 0, 0, 46, 384, 1, 0, 0, 0, 48, 386,
		1, 0, 0, 0, 50, 398, 1, 0, 0, 0, 52, 415, 1, 0, 0, 0, 54, 417, 1, 0, 0,
		0, 56, 424, 1, 0, 0, 0, 58, 432, 1, 0, 0, 0, 60, 434, 1, 0, 0, 0, 62, 436,
		1, 0, 0, 0, 64, 440, 1, 0, 0, 0, 66, 448, 1, 0, 0, 0, 68, 460, 1, 0, 0,
		0, 70, 466, 1, 0, 0, 0, 72, 468, 1, 0, 0, 0, 74, 480, 1, 0, 0, 0, 76, 78,
		3, 2, 1, 0, 77, 76, 1, 0, 0, 0, 77, 78, 1, 0, 0, 0, 78, 80, 1, 0, 0, 0,
		79, 81, 3, 4, 2, 0, 80, 79, 1, 0, 0, 0, 80, 81, 1, 0, 0, 0, 81, 83, 1,
		0, 0, 0, 82, 84, 3, 10, 5, 0, 83, 82, 1, 0, 0, 0, 83, 84, 1, 0, 0, 0, 84,
		86, 1, 0, 0, 0, 85, 87, 3, 48, 24, 0, 86, 85, 1, 0, 0, 0, 86, 87, 1, 0,
		0, 0, 87, 89, 1, 0, 0, 0, 88, 90, 3, 56, 28, 0, 89, 88, 1, 0, 0, 0, 89,
		90, 1, 0, 0, 0, 90, 92, 1, 0, 0, 0, 91, 93, 3, 50, 25, 0, 92, 91, 1, 0,
		0, 0, 92, 93, 1, 0, 0, 0, 93, 95, 1, 0, 0, 0, 94, 96, 3, 66, 33, 0, 95,
		94, 1, 0, 0, 0, 95, 96, 1, 0, 0, 0, 96, 98, 1, 0, 0, 0, 97, 99, 3, 72,
		36, 0, 98, 97, 1, 0, 0, 0, 98, 99, 1, 0, 0, 0, 99, 101, 1, 0, 0, 0, 100,
		102, 3, 74, 37, 0, 101, 100, 1, 0, 0, 0, 101, 102, 1, 0, 0, 0, 102, 103,
		1, 0, 0, 0, 103, 104, 5, 0, 0, 1, 104, 1, 1, 0, 0, 0, 105, 106, 5, 9, 0,
		0, 106, 107, 5, 59, 0, 0, 107, 108, 3, 12, 6, 0, 108, 109, 5, 60, 0, 0,
		109, 3, 1, 0, 0, 0, 110, 111, 5, 1, 0, 0, 111, 112, 5, 59, 0, 0, 112, 113,
		3, 6, 3, 0, 113, 114, 5, 60, 0, 0, 114, 5, 1, 0, 0, 0, 115, 120, 3, 8,
		4, 0, 116, 117, 5, 63, 0, 0, 117, 119, 3, 8, 4, 0, 118, 116, 1, 0, 0, 0,
		119, 122, 1, 0, 0, 0, 120, 118, 1, 0, 0, 0, 120, 121, 1, 0, 0, 0, 121,
		7, 1, 0, 0, 0, 122, 120, 1, 0, 0, 0, 123, 126, 3, 24, 12, 0, 124, 125,
		5, 77, 0, 0, 125, 127, 7, 0, 0, 0, 126, 124, 1, 0, 0, 0, 126, 127, 1, 0,
		0, 0, 127, 9, 1, 0, 0, 0, 128, 129, 5, 2, 0, 0, 129, 130, 5, 59, 0, 0,
		130, 133, 3, 12, 6, 0, 131, 132, 5, 63, 0, 0, 132, 134, 5, 10, 0, 0, 133,
		131, 1, 0, 0, 0, 133, 134, 1, 0, 0, 0, 134, 135, 1, 0, 0, 0, 135, 136,
		5, 60, 0, 0, 136, 11, 1, 0, 0, 0, 137, 138, 6, 6, -1, 0, 138, 139, 5, 59,
		0, 0, 139, 140, 3, 12, 6, 0, 140, 141, 5, 60, 0, 0, 141, 155, 1, 0, 0,
		0, 142, 143, 5, 2, 0, 0, 143, 144, 5, 59, 0, 0, 144, 145, 3, 12, 6, 0,
		145, 146, 5, 60, 0, 0, 146, 155, 1, 0, 0, 0, 147, 148, 5, 13, 0, 0, 148,
		155, 3, 12, 6, 8, 149, 150, 5, 83, 0, 0, 150, 155, 3, 12, 6, 7, 151, 155,
		3, 14, 7, 0, 152, 155, 3, 16, 8, 0, 153, 155, 3, 18, 9, 0, 154, 137, 1,
		0, 0, 0, 154, 142, 1, 0, 0, 0, 154, 147, 1, 0, 0, 0, 154, 149, 1, 0, 0,
		0, 154, 151, 1, 0, 0, 0, 154, 152, 1, 0, 0, 0, 154, 153, 1, 0, 0, 0, 155,
		166, 1, 0, 0, 0, 156, 157, 10, 6, 0, 0, 157, 158, 5, 11, 0, 0, 158, 165,
		3, 12, 6, 7, 159, 160, 10, 5, 0, 0, 160, 165, 3, 12, 6, 6, 161, 162, 10,
		4, 0, 0, 162, 163, 5, 12, 0, 0, 163, 165, 3, 12, 6, 5, 164, 156, 1, 0,
		0, 0, 164, 159, 1, 0, 0, 0, 164, 161, 1, 0, 0, 0, 165, 168, 1, 0, 0, 0,
		166, 164, 1, 0, 0, 0, 166, 167, 1, 0, 0, 0, 167, 13, 1, 0, 0, 0, 168, 166,
		1, 0, 0, 0, 169, 172, 3, 20, 10, 0, 170, 173, 3, 26, 13, 0, 171, 173, 3,
		28, 14, 0, 172, 170, 1, 0, 0, 0, 172, 171, 1, 0, 0, 0, 173, 174, 1, 0,
		0, 0, 174, 175, 3, 38, 19, 0, 175, 307, 1, 0, 0, 0, 176, 177, 3, 20, 10,
		0, 177, 178, 3, 30, 15, 0, 178, 179, 3, 38, 19, 0, 179, 307, 1, 0, 0, 0,
		180, 181, 3, 20, 10, 0, 181, 182, 3, 32, 16, 0, 182, 183, 3, 38, 19, 0,
		183, 307, 1, 0, 0, 0, 184, 185, 3, 20, 10, 0, 185, 186, 3, 34, 17, 0, 186,
		187, 3, 44, 22, 0, 187, 307, 1, 0, 0, 0, 188, 189, 3, 20, 10, 0, 189, 190,
		3, 36, 18, 0, 190, 191, 3, 44, 22, 0, 191, 307, 1, 0, 0, 0, 192, 193, 3,
		20, 10, 0, 193, 194, 5, 50, 0, 0, 194, 195, 3, 44, 22, 0, 195, 307, 1,
		0, 0, 0, 196, 197, 5, 13, 0, 0, 197, 200, 3, 20, 10, 0, 198, 201, 3, 26,
		13, 0, 199, 201, 3, 28, 14, 0, 200, 198, 1, 0, 0, 0, 200, 199, 1, 0, 0,
		0, 201, 202, 1, 0, 0, 0, 202, 203, 3, 38, 19, 0, 203, 307, 1, 0, 0, 0,
		204, 205, 5, 13, 0, 0, 205, 206, 3, 20, 10, 0, 206, 207, 3, 30, 15, 0,
		207, 208, 3, 38, 19, 0, 208, 307, 1, 0, 0, 0, 209, 210, 5, 13, 0, 0, 210,
		211, 3, 20, 10, 0, 211, 212, 3, 32, 16, 0, 212, 213, 3, 38, 19, 0, 213,
		307, 1, 0, 0, 0, 214, 215, 5, 13, 0, 0, 215, 216, 3, 20, 10, 0, 216, 217,
		3, 34, 17, 0, 217, 218, 3, 44, 22, 0, 218, 307, 1, 0, 0, 0, 219, 220, 5,
		13, 0, 0, 220, 221, 3, 20, 10, 0, 221, 222, 3, 36, 18, 0, 222, 223, 3,
		44, 22, 0, 223, 307, 1, 0, 0, 0, 224, 225, 3, 20, 10, 0, 225, 228, 5, 13,
		0, 0, 226, 229, 3, 26, 13, 0, 227, 229, 3, 28, 14, 0, 228, 226, 1, 0, 0,
		0, 228, 227, 1, 0, 0, 0, 229, 230, 1, 0, 0, 0, 230, 231, 3, 38, 19, 0,
		231, 307, 1, 0, 0, 0, 232, 233, 3, 20, 10, 0, 233, 234, 5, 13, 0, 0, 234,
		235, 3, 30, 15, 0, 235, 236, 3, 38, 19, 0, 236, 307, 1, 0, 0, 0, 237, 238,
		3, 20, 10, 0, 238, 239, 5, 13, 0, 0, 239, 240, 3, 32, 16, 0, 240, 241,
		3, 38, 19, 0, 241, 307, 1, 0, 0, 0, 242, 243, 3, 20, 10, 0, 243, 244, 5,
		13, 0, 0, 244, 245, 3, 34, 17, 0, 245, 246, 3, 44, 22, 0, 246, 307, 1,
		0, 0, 0, 247, 248, 3, 20, 10, 0, 248, 249, 5, 13, 0, 0, 249, 250, 3, 36,
		18, 0, 250, 251, 3, 44, 22, 0, 251, 307, 1, 0, 0, 0, 252, 255, 3, 20, 10,
		0, 253, 256, 3, 26, 13, 0, 254, 256, 3, 28, 14, 0, 255, 253, 1, 0, 0, 0,
		255, 254, 1, 0, 0, 0, 256, 257, 1, 0, 0, 0, 257, 258, 3, 40, 20, 0, 258,
		307, 1, 0, 0, 0, 259, 262, 3, 20, 10, 0, 260, 263, 3, 26, 13, 0, 261, 263,
		3, 28, 14, 0, 262, 260, 1, 0, 0, 0, 262, 261, 1, 0, 0, 0, 263, 264, 1,
		0, 0, 0, 264, 265, 3, 42, 21, 0, 265, 307, 1, 0, 0, 0, 266, 267, 3, 20,
		10, 0, 267, 268, 3, 34, 17, 0, 268, 269, 3, 44, 22, 0, 269, 307, 1, 0,
		0, 0, 270, 273, 3, 22, 11, 0, 271, 274, 3, 26, 13, 0, 272, 274, 3, 28,
		14, 0, 273, 271, 1, 0, 0, 0, 273, 272, 1, 0, 0, 0, 274, 275, 1, 0, 0, 0,
		275, 276, 3, 38, 19, 0, 276, 307, 1, 0, 0, 0, 277, 280, 3, 22, 11, 0, 278,
		281, 3, 26, 13, 0, 279, 281, 3, 28, 14, 0, 280, 278, 1, 0, 0, 0, 280, 279,
		1, 0, 0, 0, 281, 282, 1, 0, 0, 0, 282, 283, 3, 42, 21, 0, 283, 307, 1,
		0, 0, 0, 284, 285, 3, 22, 11, 0, 285, 286, 3, 34, 17, 0, 286, 287, 3, 44,
		22, 0, 287, 307, 1, 0, 0, 0, 288, 289, 3, 22, 11, 0, 289, 290, 3, 32, 16,
		0, 290, 291, 3, 38, 19, 0, 291, 307, 1, 0, 0, 0, 292, 293, 3, 22, 11, 0,
		293, 294, 3, 36, 18, 0, 294, 295, 3, 44, 22, 0, 295, 307, 1, 0, 0, 0, 296,
		299, 3, 22, 11, 0, 297, 300, 3, 26, 13, 0, 298, 300, 3, 28, 14, 0, 299,
		297, 1, 0, 0, 0, 299, 298, 1, 0, 0, 0, 300, 301, 1, 0, 0, 0, 301, 302,
		3, 40, 20, 0, 302, 307, 1, 0, 0, 0, 303, 307, 7, 1, 0, 0, 304, 307, 5,
		74, 0, 0, 305, 307, 5, 76, 0, 0, 306, 169, 1, 0, 0, 0, 306, 176, 1, 0,
		0, 0, 306, 180, 1, 0, 0, 0, 306, 184, 1, 0, 0, 0, 306, 188, 1, 0, 0, 0,
		306, 192, 1, 0, 0, 0, 306, 196, 1, 0, 0, 0, 306, 204, 1, 0, 0, 0, 306,
		209, 1, 0, 0, 0, 306, 214, 1, 0, 0, 0, 306, 219, 1, 0, 0, 0, 306, 224,
		1, 0, 0, 0, 306, 232, 1, 0, 0, 0, 306, 237, 1, 0, 0, 0, 306, 242, 1, 0,
		0, 0, 306, 247, 1, 0, 0, 0, 306, 252, 1, 0, 0, 0, 306, 259, 1, 0, 0, 0,
		306, 266, 1, 0, 0, 0, 306, 270, 1, 0, 0, 0, 306, 277, 1, 0, 0, 0, 306,
		284, 1, 0, 0, 0, 306, 288, 1, 0, 0, 0, 306, 292, 1, 0, 0, 0, 306, 296,
		1, 0, 0, 0, 306, 303, 1, 0, 0, 0, 306, 304, 1, 0, 0, 0, 306, 305, 1, 0,
		0, 0, 307, 15, 1, 0, 0, 0, 308, 316, 5, 72, 0, 0, 309, 316, 5, 73, 0, 0,
		310, 316, 5, 71, 0, 0, 311, 316, 5, 70, 0, 0, 312, 316, 5, 79, 0, 0, 313,
		316, 5, 84, 0, 0, 314, 316, 5, 85, 0, 0, 315, 308, 1, 0, 0, 0, 315, 309,
		1, 0, 0, 0, 315, 310, 1, 0, 0, 0, 315, 311, 1, 0, 0, 0, 315, 312, 1, 0,
		0, 0, 315, 313, 1, 0, 0, 0, 315, 314, 1, 0, 0, 0, 316, 17, 1, 0, 0, 0,
		317, 318, 5, 69, 0, 0, 318, 19, 1, 0, 0, 0, 319, 324, 3, 24, 12, 0, 320,
		321, 5, 63, 0, 0, 321, 323, 3, 24, 12, 0, 322, 320, 1, 0, 0, 0, 323, 326,
		1, 0, 0, 0, 324, 322, 1, 0, 0, 0, 324, 325, 1, 0, 0, 0, 325, 21, 1, 0,
		0, 0, 326, 324, 1, 0, 0, 0, 327, 328, 5, 32, 0, 0, 328, 329, 5, 59, 0,
		0, 329, 330, 3, 24, 12, 0, 330, 331, 5, 63, 0, 0, 331, 336, 3, 24, 12,
		0, 332, 333, 5, 63, 0, 0, 333, 335, 3, 24, 12, 0, 334, 332, 1, 0, 0, 0,
		335, 338, 1, 0, 0, 0, 336, 334, 1, 0, 0, 0, 336, 337, 1, 0, 0, 0, 337,
		339, 1, 0, 0, 0, 338, 336, 1, 0, 0, 0, 339, 340, 5, 60, 0, 0, 340, 23,
		1, 0, 0, 0, 341, 342, 7, 2, 0, 0, 342, 25, 1, 0, 0, 0, 343, 344, 7, 3,
		0, 0, 344, 27, 1, 0, 0, 0, 345, 346, 5, 58, 0, 0, 346, 347, 7, 4, 0, 0,
		347, 29, 1, 0, 0, 0, 348, 349, 7, 5, 0, 0, 349, 31, 1, 0, 0, 0, 350, 351,
		7, 6, 0, 0, 351, 33, 1, 0, 0, 0, 352, 353, 7, 7, 0, 0, 353, 35, 1, 0, 0,
		0, 354, 355, 7, 8, 0, 0, 355, 37, 1, 0, 0, 0, 356, 357, 7, 9, 0, 0, 357,
		39, 1, 0, 0, 0, 358, 359, 5, 30, 0, 0, 359, 360, 5, 59, 0, 0, 360, 361,
		3, 38, 19, 0, 361, 362, 5, 60, 0, 0, 362, 41, 1, 0, 0, 0, 363, 364, 5,
		31, 0, 0, 364, 367, 5, 59, 0, 0, 365, 368, 5, 68, 0, 0, 366, 368, 3, 38,
		19, 0, 367, 365, 1, 0, 0, 0, 367, 366, 1, 0, 0, 0, 368, 369, 1, 0, 0, 0,
		369, 370, 5, 60, 0, 0, 370, 43, 1, 0, 0, 0, 371, 372, 5, 61, 0, 0, 372,
		377, 3, 46, 23, 0, 373, 374, 5, 63, 0, 0, 374, 376, 3, 46, 23, 0, 375,
		373, 1, 0, 0, 0, 376, 379, 1, 0, 0, 0, 377, 375, 1, 0, 0, 0, 377, 378,
		1, 0, 0, 0, 378, 380, 1, 0, 0, 0, 379, 377, 1, 0, 0, 0, 380, 381, 5, 62,
		0, 0, 381, 45, 1, 0, 0, 0, 382, 385, 3, 42, 21, 0, 383, 385, 3, 38, 19,
		0, 384, 382, 1, 0, 0, 0, 384, 383, 1, 0, 0, 0, 385, 47, 1, 0, 0, 0, 386,
		387, 5, 3, 0, 0, 387, 388, 5, 59, 0, 0, 388, 393, 3, 24, 12, 0, 389, 390,
		5, 63, 0, 0, 390, 392, 3, 24, 12, 0, 391, 389, 1, 0, 0, 0, 392, 395, 1,
		0, 0, 0, 393, 391, 1, 0, 0, 0, 393, 394, 1, 0, 0, 0, 394, 396, 1, 0, 0,
		0, 395, 393, 1, 0, 0, 0, 396, 397, 5, 60, 0, 0, 397, 49, 1, 0, 0, 0, 398,
		399, 5, 4, 0, 0, 399, 400, 5, 59, 0, 0, 400, 401, 3, 52, 26, 0, 401, 402,
		5, 60, 0, 0, 402, 51, 1, 0, 0, 0, 403, 404, 3, 60, 30, 0, 404, 405, 3,
		26, 13, 0, 405, 406, 3, 38, 19, 0, 406, 416, 1, 0, 0, 0, 407, 408, 3, 62,
		31, 0, 408, 409, 3, 26, 13, 0, 409, 410, 3, 38, 19, 0, 410, 416, 1, 0,
		0, 0, 411, 412, 3, 54, 27, 0, 412, 413, 3, 26, 13, 0, 413, 414, 3, 38,
		19, 0, 414, 416, 1, 0, 0, 0, 415, 403, 1, 0, 0, 0, 415, 407, 1, 0, 0, 0,
		415, 411, 1, 0, 0, 0, 416, 53, 1, 0, 0, 0, 417, 418, 7, 10, 0, 0, 418,
		419, 5, 59, 0, 0, 419, 420, 5, 74, 0, 0, 420, 421, 5, 60, 0, 0, 421, 422,
		5, 64, 0, 0, 422, 423, 3, 24, 12, 0, 423, 55, 1, 0, 0, 0, 424, 425, 5,
		5, 0, 0, 425, 426, 5, 59, 0, 0, 426, 427, 3, 58, 29, 0, 427, 428, 5, 60,
		0, 0, 428, 57, 1, 0, 0, 0, 429, 433, 3, 60, 30, 0, 430, 433, 3, 62, 31,
		0, 431, 433, 3, 64, 32, 0, 432, 429, 1, 0, 0, 0, 432, 430, 1, 0, 0, 0,
		432, 431, 1, 0, 0, 0, 433, 59, 1, 0, 0, 0, 434, 435, 7, 11, 0, 0, 435,
		61, 1, 0, 0, 0, 436, 437, 7, 12, 0, 0, 437, 438, 5, 64, 0, 0, 438, 439,
		3, 24, 12, 0, 439, 63, 1, 0, 0, 0, 440, 441, 7, 10, 0, 0, 441, 442, 5,
		59, 0, 0, 442, 443, 5, 74, 0, 0, 443, 446, 5, 60, 0, 0, 444, 445, 5, 64,
		0, 0, 445, 447, 3, 24, 12, 0, 446, 444, 1, 0, 0, 0, 446, 447, 1, 0, 0,
		0, 447, 65, 1, 0, 0, 0, 448, 449, 5, 6, 0, 0, 449, 450, 5, 59, 0, 0, 450,
		455, 3, 68, 34, 0, 451, 452, 5, 63, 0, 0, 452, 454, 3, 68, 34, 0, 453,
		451, 1, 0, 0, 0, 454, 457, 1, 0, 0, 0, 455, 453, 1, 0, 0, 0, 455, 456,
		1, 0, 0, 0, 456, 458, 1, 0, 0, 0, 457, 455, 1, 0, 0, 0, 458, 459, 5, 60,
		0, 0, 459, 67, 1, 0, 0, 0, 460, 464, 3, 70, 35, 0, 461, 462, 5, 67, 0,
		0, 462, 465, 7, 0, 0, 0, 463, 465, 7, 0, 0, 0, 464, 461, 1, 0, 0, 0, 464,
		463, 1, 0, 0, 0, 464, 465, 1, 0, 0, 0, 465, 69, 1, 0, 0, 0, 466, 467, 7,
		13, 0, 0, 467, 71, 1, 0, 0, 0, 468, 469, 5, 7, 0, 0, 469, 470, 5, 59, 0,
		0, 470, 475, 5, 74, 0, 0, 471, 472, 5, 63, 0, 0, 472, 474, 5, 74, 0, 0,
		473, 471, 1, 0, 0, 0, 474, 477, 1, 0, 0, 0, 475, 473, 1, 0, 0, 0, 475,
		476, 1, 0, 0, 0, 476, 478, 1, 0, 0, 0, 477, 475, 1, 0, 0, 0, 478, 479,
		5, 60, 0, 0, 479, 73, 1, 0, 0, 0, 480, 481, 5, 8, 0, 0, 481, 482, 5, 59,
		0, 0, 482, 483, 7, 14, 0, 0, 483, 484, 5, 60, 0, 0, 484, 75, 1, 0, 0, 0,
		37, 77, 80, 83, 86, 89, 92, 95, 98, 101, 120, 126, 133, 154, 164, 166,
		172, 200, 228, 255, 262, 273, 280, 299, 306, 315, 324, 336, 367, 377, 384,
		393, 415, 432, 446, 455, 464, 475,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// LEQLParserInit initializes any static state used to implement LEQLParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewLEQLParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func LEQLParserInit() {
	staticData := &LEQLParserParserStaticData
	staticData.once.Do(leqlparserParserInit)
}

// NewLEQLParser produces a new parser instance for the optional input antlr.TokenStream.
func NewLEQLParser(input antlr.TokenStream) *LEQLParser {
	LEQLParserInit()
	this := new(LEQLParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &LEQLParserParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "LEQLParser.g4"

	return this
}

// LEQLParser tokens.
const (
	LEQLParserEOF                               = antlr.TokenEOF
	LEQLParserSELECT                            = 1
	LEQLParserWHERE                             = 2
	LEQLParserGROUPBY                           = 3
	LEQLParserHAVING                            = 4
	LEQLParserCALCULATE                         = 5
	LEQLParserSORT                              = 6
	LEQLParserLIMIT                             = 7
	LEQLParserTIMESLICE                         = 8
	LEQLParserFROM                              = 9
	LEQLParserLOOSE                             = 10
	LEQLParserAND                               = 11
	LEQLParserOR                                = 12
	LEQLParserNOT                               = 13
	LEQLParserICONTAINS_ALL_OP                  = 14
	LEQLParserICONTAINS_ANY_OP                  = 15
	LEQLParserCONTAINS_ALL_OP                   = 16
	LEQLParserCONTAINS_ANY_OP                   = 17
	LEQLParserISTARTS_WITH_ANY_OP               = 18
	LEQLParserSTARTS_WITH_ANY_OP                = 19
	LEQLParserIENDS_WITH_ANY_OP                 = 20
	LEQLParserENDS_WITH_ANY_OP                  = 21
	LEQLParserISTARTS_WITH_OP                   = 22
	LEQLParserSTARTS_WITH_OP                    = 23
	LEQLParserIENDS_WITH_OP                     = 24
	LEQLParserENDS_WITH_OP                      = 25
	LEQLParserICONTAINS_OP                      = 26
	LEQLParserCONTAINS_OP                       = 27
	LEQLParserIIN_OP                            = 28
	LEQLParserIN_OP                             = 29
	LEQLParserNOCASE                            = 30
	LEQLParserIP_FUNC                           = 31
	LEQLParserALL_FUNC                          = 32
	LEQLParserSTANDARDDEVIATION                 = 33
	LEQLParserPERCENTILE                        = 34
	LEQLParserAVERAGE                           = 35
	LEQLParserUNIQUE                            = 36
	LEQLParserCOUNT                             = 37
	LEQLParserBYTES                             = 38
	LEQLParserPCTL                              = 39
	LEQLParserSUM                               = 40
	LEQLParserMIN                               = 41
	LEQLParserMAX                               = 42
	LEQLParserSD                                = 43
	LEQLParserASCENDING                         = 44
	LEQLParserDESCENDING                        = 45
	LEQLParserASC                               = 46
	LEQLParserDESC                              = 47
	LEQLParserSTRICT_NEQ                        = 48
	LEQLParserREGEX_NEQ                         = 49
	LEQLParserNEQ                               = 50
	LEQLParserREGEX_EQ                          = 51
	LEQLParserGTE                               = 52
	LEQLParserLTE                               = 53
	LEQLParserSTRICT_EQ                         = 54
	LEQLParserEQ                                = 55
	LEQLParserGT                                = 56
	LEQLParserLT                                = 57
	LEQLParserBANG                              = 58
	LEQLParserLPAREN                            = 59
	LEQLParserRPAREN                            = 60
	LEQLParserLBRACKET                          = 61
	LEQLParserRBRACKET                          = 62
	LEQLParserCOMMA                             = 63
	LEQLParserCOLON                             = 64
	LEQLParserDOT                               = 65
	LEQLParserSTAR                              = 66
	LEQLParserHASH                              = 67
	LEQLParserIP_CIDR                           = 68
	LEQLParserREGEX                             = 69
	LEQLParserTRIPLE_SINGLE_STRING              = 70
	LEQLParserTRIPLE_DOUBLE_STRING              = 71
	LEQLParserDOUBLE_STRING                     = 72
	LEQLParserSINGLE_STRING                     = 73
	LEQLParserNUMBER                            = 74
	LEQLParserTIME_UNIT                         = 75
	LEQLParserVARIABLE                          = 76
	LEQLParserIDENTIFIER                        = 77
	LEQLParserWS                                = 78
	LEQLParserESCAPED_BARE_VALUE                = 79
	LEQLParserKEY_EXISTS                        = 80
	LEQLParserUNTERMINATED_TRIPLE_DOUBLE_STRING = 81
	LEQLParserUNTERMINATED_TRIPLE_SINGLE_STRING = 82
	LEQLParserHYPHEN                            = 83
	LEQLParserNEGATIVE_BARE                     = 84
	LEQLParserLEADING_HYPHEN_BARE               = 85
)

// LEQLParser rules.
const (
	LEQLParserRULE_query                    = 0
	LEQLParserRULE_fromClause               = 1
	LEQLParserRULE_selectClause             = 2
	LEQLParserRULE_selectFieldList          = 3
	LEQLParserRULE_selectField              = 4
	LEQLParserRULE_whereClause              = 5
	LEQLParserRULE_expression               = 6
	LEQLParserRULE_condition                = 7
	LEQLParserRULE_keywordSearch            = 8
	LEQLParserRULE_regexSearch              = 9
	LEQLParserRULE_fieldList                = 10
	LEQLParserRULE_allFieldList             = 11
	LEQLParserRULE_fieldName                = 12
	LEQLParserRULE_comparisonOp             = 13
	LEQLParserRULE_bangOrderingOp           = 14
	LEQLParserRULE_regexMatchOp             = 15
	LEQLParserRULE_stringOp                 = 16
	LEQLParserRULE_setOp                    = 17
	LEQLParserRULE_listStringOp             = 18
	LEQLParserRULE_value                    = 19
	LEQLParserRULE_nocaseValue              = 20
	LEQLParserRULE_ipValue                  = 21
	LEQLParserRULE_valueList                = 22
	LEQLParserRULE_valueListItem            = 23
	LEQLParserRULE_groupbyClause            = 24
	LEQLParserRULE_havingClause             = 25
	LEQLParserRULE_havingCondition          = 26
	LEQLParserRULE_havingPercentileFunction = 27
	LEQLParserRULE_calculateClause          = 28
	LEQLParserRULE_calcExpr                 = 29
	LEQLParserRULE_calcFunction             = 30
	LEQLParserRULE_calcFunctionWithField    = 31
	LEQLParserRULE_percentileFunction       = 32
	LEQLParserRULE_sortClause               = 33
	LEQLParserRULE_sortSpec                 = 34
	LEQLParserRULE_sortDirection            = 35
	LEQLParserRULE_limitClause              = 36
	LEQLParserRULE_timesliceClause          = 37
)

// IQueryContext is an interface to support dynamic dispatch.
type IQueryContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	EOF() antlr.TerminalNode
	FromClause() IFromClauseContext
	SelectClause() ISelectClauseContext
	WhereClause() IWhereClauseContext
	GroupbyClause() IGroupbyClauseContext
	CalculateClause() ICalculateClauseContext
	HavingClause() IHavingClauseContext
	SortClause() ISortClauseContext
	LimitClause() ILimitClauseContext
	TimesliceClause() ITimesliceClauseContext

	// IsQueryContext differentiates from other interfaces.
	IsQueryContext()
}

type QueryContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyQueryContext() *QueryContext {
	var p = new(QueryContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_query
	return p
}

func InitEmptyQueryContext(p *QueryContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_query
}

func (*QueryContext) IsQueryContext() {}

func NewQueryContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *QueryContext {
	var p = new(QueryContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_query

	return p
}

func (s *QueryContext) GetParser() antlr.Parser { return s.parser }

func (s *QueryContext) EOF() antlr.TerminalNode {
	return s.GetToken(LEQLParserEOF, 0)
}

func (s *QueryContext) FromClause() IFromClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFromClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFromClauseContext)
}

func (s *QueryContext) SelectClause() ISelectClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISelectClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISelectClauseContext)
}

func (s *QueryContext) WhereClause() IWhereClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IWhereClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IWhereClauseContext)
}

func (s *QueryContext) GroupbyClause() IGroupbyClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IGroupbyClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IGroupbyClauseContext)
}

func (s *QueryContext) CalculateClause() ICalculateClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICalculateClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICalculateClauseContext)
}

func (s *QueryContext) HavingClause() IHavingClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IHavingClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IHavingClauseContext)
}

func (s *QueryContext) SortClause() ISortClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISortClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISortClauseContext)
}

func (s *QueryContext) LimitClause() ILimitClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILimitClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILimitClauseContext)
}

func (s *QueryContext) TimesliceClause() ITimesliceClauseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITimesliceClauseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITimesliceClauseContext)
}

func (s *QueryContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *QueryContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *QueryContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterQuery(s)
	}
}

func (s *QueryContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitQuery(s)
	}
}

func (s *QueryContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitQuery(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) Query() (localctx IQueryContext) {
	localctx = NewQueryContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, LEQLParserRULE_query)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(77)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserFROM {
		{
			p.SetState(76)
			p.FromClause()
		}

	}
	p.SetState(80)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserSELECT {
		{
			p.SetState(79)
			p.SelectClause()
		}

	}
	p.SetState(83)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserWHERE {
		{
			p.SetState(82)
			p.WhereClause()
		}

	}
	p.SetState(86)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserGROUPBY {
		{
			p.SetState(85)
			p.GroupbyClause()
		}

	}
	p.SetState(89)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserCALCULATE {
		{
			p.SetState(88)
			p.CalculateClause()
		}

	}
	p.SetState(92)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserHAVING {
		{
			p.SetState(91)
			p.HavingClause()
		}

	}
	p.SetState(95)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserSORT {
		{
			p.SetState(94)
			p.SortClause()
		}

	}
	p.SetState(98)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserLIMIT {
		{
			p.SetState(97)
			p.LimitClause()
		}

	}
	p.SetState(101)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserTIMESLICE {
		{
			p.SetState(100)
			p.TimesliceClause()
		}

	}
	{
		p.SetState(103)
		p.Match(LEQLParserEOF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFromClauseContext is an interface to support dynamic dispatch.
type IFromClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	FROM() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	Expression() IExpressionContext
	RPAREN() antlr.TerminalNode

	// IsFromClauseContext differentiates from other interfaces.
	IsFromClauseContext()
}

type FromClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFromClauseContext() *FromClauseContext {
	var p = new(FromClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_fromClause
	return p
}

func InitEmptyFromClauseContext(p *FromClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_fromClause
}

func (*FromClauseContext) IsFromClauseContext() {}

func NewFromClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FromClauseContext {
	var p = new(FromClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_fromClause

	return p
}

func (s *FromClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *FromClauseContext) FROM() antlr.TerminalNode {
	return s.GetToken(LEQLParserFROM, 0)
}

func (s *FromClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *FromClauseContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *FromClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *FromClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FromClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FromClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterFromClause(s)
	}
}

func (s *FromClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitFromClause(s)
	}
}

func (s *FromClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitFromClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) FromClause() (localctx IFromClauseContext) {
	localctx = NewFromClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 2, LEQLParserRULE_fromClause)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(105)
		p.Match(LEQLParserFROM)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(106)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(107)
		p.expression(0)
	}
	{
		p.SetState(108)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISelectClauseContext is an interface to support dynamic dispatch.
type ISelectClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	SELECT() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	SelectFieldList() ISelectFieldListContext
	RPAREN() antlr.TerminalNode

	// IsSelectClauseContext differentiates from other interfaces.
	IsSelectClauseContext()
}

type SelectClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySelectClauseContext() *SelectClauseContext {
	var p = new(SelectClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_selectClause
	return p
}

func InitEmptySelectClauseContext(p *SelectClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_selectClause
}

func (*SelectClauseContext) IsSelectClauseContext() {}

func NewSelectClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SelectClauseContext {
	var p = new(SelectClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_selectClause

	return p
}

func (s *SelectClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *SelectClauseContext) SELECT() antlr.TerminalNode {
	return s.GetToken(LEQLParserSELECT, 0)
}

func (s *SelectClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *SelectClauseContext) SelectFieldList() ISelectFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISelectFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISelectFieldListContext)
}

func (s *SelectClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *SelectClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SelectClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SelectClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSelectClause(s)
	}
}

func (s *SelectClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSelectClause(s)
	}
}

func (s *SelectClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSelectClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) SelectClause() (localctx ISelectClauseContext) {
	localctx = NewSelectClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, LEQLParserRULE_selectClause)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(110)
		p.Match(LEQLParserSELECT)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(111)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(112)
		p.SelectFieldList()
	}
	{
		p.SetState(113)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISelectFieldListContext is an interface to support dynamic dispatch.
type ISelectFieldListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllSelectField() []ISelectFieldContext
	SelectField(i int) ISelectFieldContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsSelectFieldListContext differentiates from other interfaces.
	IsSelectFieldListContext()
}

type SelectFieldListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySelectFieldListContext() *SelectFieldListContext {
	var p = new(SelectFieldListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_selectFieldList
	return p
}

func InitEmptySelectFieldListContext(p *SelectFieldListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_selectFieldList
}

func (*SelectFieldListContext) IsSelectFieldListContext() {}

func NewSelectFieldListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SelectFieldListContext {
	var p = new(SelectFieldListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_selectFieldList

	return p
}

func (s *SelectFieldListContext) GetParser() antlr.Parser { return s.parser }

func (s *SelectFieldListContext) AllSelectField() []ISelectFieldContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ISelectFieldContext); ok {
			len++
		}
	}

	tst := make([]ISelectFieldContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ISelectFieldContext); ok {
			tst[i] = t.(ISelectFieldContext)
			i++
		}
	}

	return tst
}

func (s *SelectFieldListContext) SelectField(i int) ISelectFieldContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISelectFieldContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISelectFieldContext)
}

func (s *SelectFieldListContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserCOMMA)
}

func (s *SelectFieldListContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, i)
}

func (s *SelectFieldListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SelectFieldListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SelectFieldListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSelectFieldList(s)
	}
}

func (s *SelectFieldListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSelectFieldList(s)
	}
}

func (s *SelectFieldListContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSelectFieldList(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) SelectFieldList() (localctx ISelectFieldListContext) {
	localctx = NewSelectFieldListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 6, LEQLParserRULE_selectFieldList)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(115)
		p.SelectField()
	}
	p.SetState(120)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == LEQLParserCOMMA {
		{
			p.SetState(116)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(117)
			p.SelectField()
		}

		p.SetState(122)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISelectFieldContext is an interface to support dynamic dispatch.
type ISelectFieldContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	FieldName() IFieldNameContext
	AllIDENTIFIER() []antlr.TerminalNode
	IDENTIFIER(i int) antlr.TerminalNode
	LEADING_HYPHEN_BARE() antlr.TerminalNode
	NEGATIVE_BARE() antlr.TerminalNode

	// IsSelectFieldContext differentiates from other interfaces.
	IsSelectFieldContext()
}

type SelectFieldContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySelectFieldContext() *SelectFieldContext {
	var p = new(SelectFieldContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_selectField
	return p
}

func InitEmptySelectFieldContext(p *SelectFieldContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_selectField
}

func (*SelectFieldContext) IsSelectFieldContext() {}

func NewSelectFieldContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SelectFieldContext {
	var p = new(SelectFieldContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_selectField

	return p
}

func (s *SelectFieldContext) GetParser() antlr.Parser { return s.parser }

func (s *SelectFieldContext) FieldName() IFieldNameContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldNameContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldNameContext)
}

func (s *SelectFieldContext) AllIDENTIFIER() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserIDENTIFIER)
}

func (s *SelectFieldContext) IDENTIFIER(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserIDENTIFIER, i)
}

func (s *SelectFieldContext) LEADING_HYPHEN_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLEADING_HYPHEN_BARE, 0)
}

func (s *SelectFieldContext) NEGATIVE_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEGATIVE_BARE, 0)
}

func (s *SelectFieldContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SelectFieldContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SelectFieldContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSelectField(s)
	}
}

func (s *SelectFieldContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSelectField(s)
	}
}

func (s *SelectFieldContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSelectField(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) SelectField() (localctx ISelectFieldContext) {
	localctx = NewSelectFieldContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 8, LEQLParserRULE_selectField)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(123)
		p.FieldName()
	}
	p.SetState(126)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserIDENTIFIER {
		{
			p.SetState(124)
			p.Match(LEQLParserIDENTIFIER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(125)
			_la = p.GetTokenStream().LA(1)

			if !((int64((_la-77)) & ^0x3f) == 0 && ((int64(1)<<(_la-77))&385) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IWhereClauseContext is an interface to support dynamic dispatch.
type IWhereClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	WHERE() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	Expression() IExpressionContext
	RPAREN() antlr.TerminalNode
	COMMA() antlr.TerminalNode
	LOOSE() antlr.TerminalNode

	// IsWhereClauseContext differentiates from other interfaces.
	IsWhereClauseContext()
}

type WhereClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyWhereClauseContext() *WhereClauseContext {
	var p = new(WhereClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_whereClause
	return p
}

func InitEmptyWhereClauseContext(p *WhereClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_whereClause
}

func (*WhereClauseContext) IsWhereClauseContext() {}

func NewWhereClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *WhereClauseContext {
	var p = new(WhereClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_whereClause

	return p
}

func (s *WhereClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *WhereClauseContext) WHERE() antlr.TerminalNode {
	return s.GetToken(LEQLParserWHERE, 0)
}

func (s *WhereClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *WhereClauseContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *WhereClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *WhereClauseContext) COMMA() antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, 0)
}

func (s *WhereClauseContext) LOOSE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLOOSE, 0)
}

func (s *WhereClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *WhereClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *WhereClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterWhereClause(s)
	}
}

func (s *WhereClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitWhereClause(s)
	}
}

func (s *WhereClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitWhereClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) WhereClause() (localctx IWhereClauseContext) {
	localctx = NewWhereClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 10, LEQLParserRULE_whereClause)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(128)
		p.Match(LEQLParserWHERE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(129)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(130)
		p.expression(0)
	}
	p.SetState(133)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserCOMMA {
		{
			p.SetState(131)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(132)
			p.Match(LEQLParserLOOSE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}
	{
		p.SetState(135)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IExpressionContext is an interface to support dynamic dispatch.
type IExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsExpressionContext differentiates from other interfaces.
	IsExpressionContext()
}

type ExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExpressionContext() *ExpressionContext {
	var p = new(ExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_expression
	return p
}

func InitEmptyExpressionContext(p *ExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_expression
}

func (*ExpressionContext) IsExpressionContext() {}

func NewExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExpressionContext {
	var p = new(ExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_expression

	return p
}

func (s *ExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ExpressionContext) CopyAll(ctx *ExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *ExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type NotExprContext struct {
	ExpressionContext
}

func NewNotExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NotExprContext {
	var p = new(NotExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *NotExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NotExprContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *NotExprContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *NotExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNotExpr(s)
	}
}

func (s *NotExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNotExpr(s)
	}
}

func (s *NotExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNotExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type ConditionExprContext struct {
	ExpressionContext
}

func NewConditionExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ConditionExprContext {
	var p = new(ConditionExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ConditionExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConditionExprContext) Condition() IConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IConditionContext)
}

func (s *ConditionExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterConditionExpr(s)
	}
}

func (s *ConditionExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitConditionExpr(s)
	}
}

func (s *ConditionExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitConditionExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type PrefixHyphenExprContext struct {
	ExpressionContext
}

func NewPrefixHyphenExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PrefixHyphenExprContext {
	var p = new(PrefixHyphenExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *PrefixHyphenExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PrefixHyphenExprContext) HYPHEN() antlr.TerminalNode {
	return s.GetToken(LEQLParserHYPHEN, 0)
}

func (s *PrefixHyphenExprContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *PrefixHyphenExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterPrefixHyphenExpr(s)
	}
}

func (s *PrefixHyphenExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitPrefixHyphenExpr(s)
	}
}

func (s *PrefixHyphenExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitPrefixHyphenExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type OrExprContext struct {
	ExpressionContext
}

func NewOrExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *OrExprContext {
	var p = new(OrExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *OrExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OrExprContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *OrExprContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *OrExprContext) OR() antlr.TerminalNode {
	return s.GetToken(LEQLParserOR, 0)
}

func (s *OrExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterOrExpr(s)
	}
}

func (s *OrExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitOrExpr(s)
	}
}

func (s *OrExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitOrExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type RegexExprContext struct {
	ExpressionContext
}

func NewRegexExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *RegexExprContext {
	var p = new(RegexExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *RegexExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RegexExprContext) RegexSearch() IRegexSearchContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRegexSearchContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRegexSearchContext)
}

func (s *RegexExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterRegexExpr(s)
	}
}

func (s *RegexExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitRegexExpr(s)
	}
}

func (s *RegexExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitRegexExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type ImplicitAndExprContext struct {
	ExpressionContext
}

func NewImplicitAndExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ImplicitAndExprContext {
	var p = new(ImplicitAndExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ImplicitAndExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ImplicitAndExprContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ImplicitAndExprContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ImplicitAndExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterImplicitAndExpr(s)
	}
}

func (s *ImplicitAndExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitImplicitAndExpr(s)
	}
}

func (s *ImplicitAndExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitImplicitAndExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type NestedWhereExprContext struct {
	ExpressionContext
}

func NewNestedWhereExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NestedWhereExprContext {
	var p = new(NestedWhereExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *NestedWhereExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NestedWhereExprContext) WHERE() antlr.TerminalNode {
	return s.GetToken(LEQLParserWHERE, 0)
}

func (s *NestedWhereExprContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *NestedWhereExprContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *NestedWhereExprContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *NestedWhereExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNestedWhereExpr(s)
	}
}

func (s *NestedWhereExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNestedWhereExpr(s)
	}
}

func (s *NestedWhereExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNestedWhereExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type KeywordExprContext struct {
	ExpressionContext
}

func NewKeywordExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *KeywordExprContext {
	var p = new(KeywordExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *KeywordExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *KeywordExprContext) KeywordSearch() IKeywordSearchContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IKeywordSearchContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IKeywordSearchContext)
}

func (s *KeywordExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterKeywordExpr(s)
	}
}

func (s *KeywordExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitKeywordExpr(s)
	}
}

func (s *KeywordExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitKeywordExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type ParenExprContext struct {
	ExpressionContext
}

func NewParenExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ParenExprContext {
	var p = new(ParenExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ParenExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ParenExprContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *ParenExprContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ParenExprContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *ParenExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterParenExpr(s)
	}
}

func (s *ParenExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitParenExpr(s)
	}
}

func (s *ParenExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitParenExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

type AndExprContext struct {
	ExpressionContext
}

func NewAndExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AndExprContext {
	var p = new(AndExprContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *AndExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AndExprContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *AndExprContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *AndExprContext) AND() antlr.TerminalNode {
	return s.GetToken(LEQLParserAND, 0)
}

func (s *AndExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAndExpr(s)
	}
}

func (s *AndExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAndExpr(s)
	}
}

func (s *AndExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAndExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) Expression() (localctx IExpressionContext) {
	return p.expression(0)
}

func (p *LEQLParser) expression(_p int) (localctx IExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 12
	p.EnterRecursionRule(localctx, 12, LEQLParserRULE_expression, _p)
	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(154)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 12, p.GetParserRuleContext()) {
	case 1:
		localctx = NewParenExprContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(138)
			p.Match(LEQLParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(139)
			p.expression(0)
		}
		{
			p.SetState(140)
			p.Match(LEQLParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		localctx = NewNestedWhereExprContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(142)
			p.Match(LEQLParserWHERE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(143)
			p.Match(LEQLParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(144)
			p.expression(0)
		}
		{
			p.SetState(145)
			p.Match(LEQLParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 3:
		localctx = NewNotExprContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(147)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(148)
			p.expression(8)
		}

	case 4:
		localctx = NewPrefixHyphenExprContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(149)
			p.Match(LEQLParserHYPHEN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(150)
			p.expression(7)
		}

	case 5:
		localctx = NewConditionExprContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(151)
			p.Condition()
		}

	case 6:
		localctx = NewKeywordExprContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(152)
			p.KeywordSearch()
		}

	case 7:
		localctx = NewRegexExprContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(153)
			p.RegexSearch()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(166)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 14, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(164)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 13, p.GetParserRuleContext()) {
			case 1:
				localctx = NewAndExprContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, LEQLParserRULE_expression)
				p.SetState(156)

				if !(p.Precpred(p.GetParserRuleContext(), 6)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 6)", ""))
					goto errorExit
				}
				{
					p.SetState(157)
					p.Match(LEQLParserAND)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(158)
					p.expression(7)
				}

			case 2:
				localctx = NewImplicitAndExprContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, LEQLParserRULE_expression)
				p.SetState(159)

				if !(p.Precpred(p.GetParserRuleContext(), 5)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 5)", ""))
					goto errorExit
				}
				{
					p.SetState(160)
					p.expression(6)
				}

			case 3:
				localctx = NewOrExprContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, LEQLParserRULE_expression)
				p.SetState(161)

				if !(p.Precpred(p.GetParserRuleContext(), 4)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 4)", ""))
					goto errorExit
				}
				{
					p.SetState(162)
					p.Match(LEQLParserOR)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(163)
					p.expression(5)
				}

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(168)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 14, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IConditionContext is an interface to support dynamic dispatch.
type IConditionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsConditionContext differentiates from other interfaces.
	IsConditionContext()
}

type ConditionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyConditionContext() *ConditionContext {
	var p = new(ConditionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_condition
	return p
}

func InitEmptyConditionContext(p *ConditionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_condition
}

func (*ConditionContext) IsConditionContext() {}

func NewConditionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ConditionContext {
	var p = new(ConditionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_condition

	return p
}

func (s *ConditionContext) GetParser() antlr.Parser { return s.parser }

func (s *ConditionContext) CopyAll(ctx *ConditionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *ConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConditionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type AllFieldsListStringConditionContext struct {
	ConditionContext
}

func NewAllFieldsListStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllFieldsListStringConditionContext {
	var p = new(AllFieldsListStringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *AllFieldsListStringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AllFieldsListStringConditionContext) AllFieldList() IAllFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAllFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAllFieldListContext)
}

func (s *AllFieldsListStringConditionContext) ListStringOp() IListStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IListStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IListStringOpContext)
}

func (s *AllFieldsListStringConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *AllFieldsListStringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAllFieldsListStringCondition(s)
	}
}

func (s *AllFieldsListStringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAllFieldsListStringCondition(s)
	}
}

func (s *AllFieldsListStringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAllFieldsListStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type AllFieldsNocaseConditionContext struct {
	ConditionContext
}

func NewAllFieldsNocaseConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllFieldsNocaseConditionContext {
	var p = new(AllFieldsNocaseConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *AllFieldsNocaseConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AllFieldsNocaseConditionContext) AllFieldList() IAllFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAllFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAllFieldListContext)
}

func (s *AllFieldsNocaseConditionContext) NocaseValue() INocaseValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(INocaseValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(INocaseValueContext)
}

func (s *AllFieldsNocaseConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *AllFieldsNocaseConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *AllFieldsNocaseConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAllFieldsNocaseCondition(s)
	}
}

func (s *AllFieldsNocaseConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAllFieldsNocaseCondition(s)
	}
}

func (s *AllFieldsNocaseConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAllFieldsNocaseCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type VariableConditionContext struct {
	ConditionContext
}

func NewVariableConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *VariableConditionContext {
	var p = new(VariableConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *VariableConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableConditionContext) VARIABLE() antlr.TerminalNode {
	return s.GetToken(LEQLParserVARIABLE, 0)
}

func (s *VariableConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterVariableCondition(s)
	}
}

func (s *VariableConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitVariableCondition(s)
	}
}

func (s *VariableConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitVariableCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type AllFieldsIpConditionContext struct {
	ConditionContext
}

func NewAllFieldsIpConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllFieldsIpConditionContext {
	var p = new(AllFieldsIpConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *AllFieldsIpConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AllFieldsIpConditionContext) AllFieldList() IAllFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAllFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAllFieldListContext)
}

func (s *AllFieldsIpConditionContext) IpValue() IIpValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IIpValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IIpValueContext)
}

func (s *AllFieldsIpConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *AllFieldsIpConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *AllFieldsIpConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAllFieldsIpCondition(s)
	}
}

func (s *AllFieldsIpConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAllFieldsIpCondition(s)
	}
}

func (s *AllFieldsIpConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAllFieldsIpCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type AllFieldsSetConditionContext struct {
	ConditionContext
}

func NewAllFieldsSetConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllFieldsSetConditionContext {
	var p = new(AllFieldsSetConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *AllFieldsSetConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AllFieldsSetConditionContext) AllFieldList() IAllFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAllFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAllFieldListContext)
}

func (s *AllFieldsSetConditionContext) SetOp() ISetOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISetOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISetOpContext)
}

func (s *AllFieldsSetConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *AllFieldsSetConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAllFieldsSetCondition(s)
	}
}

func (s *AllFieldsSetConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAllFieldsSetCondition(s)
	}
}

func (s *AllFieldsSetConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAllFieldsSetCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegatedStringConditionContext struct {
	ConditionContext
}

func NewNegatedStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegatedStringConditionContext {
	var p = new(NegatedStringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NegatedStringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegatedStringConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *NegatedStringConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *NegatedStringConditionContext) StringOp() IStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStringOpContext)
}

func (s *NegatedStringConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *NegatedStringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNegatedStringCondition(s)
	}
}

func (s *NegatedStringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNegatedStringCondition(s)
	}
}

func (s *NegatedStringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNegatedStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type RegexMatchConditionContext struct {
	ConditionContext
}

func NewRegexMatchConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *RegexMatchConditionContext {
	var p = new(RegexMatchConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *RegexMatchConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RegexMatchConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *RegexMatchConditionContext) RegexMatchOp() IRegexMatchOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRegexMatchOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRegexMatchOpContext)
}

func (s *RegexMatchConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *RegexMatchConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterRegexMatchCondition(s)
	}
}

func (s *RegexMatchConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitRegexMatchCondition(s)
	}
}

func (s *RegexMatchConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitRegexMatchCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NocaseConditionContext struct {
	ConditionContext
}

func NewNocaseConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NocaseConditionContext {
	var p = new(NocaseConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NocaseConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NocaseConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *NocaseConditionContext) NocaseValue() INocaseValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(INocaseValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(INocaseValueContext)
}

func (s *NocaseConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *NocaseConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *NocaseConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNocaseCondition(s)
	}
}

func (s *NocaseConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNocaseCondition(s)
	}
}

func (s *NocaseConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNocaseCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegatedListStringConditionContext struct {
	ConditionContext
}

func NewNegatedListStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegatedListStringConditionContext {
	var p = new(NegatedListStringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NegatedListStringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegatedListStringConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *NegatedListStringConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *NegatedListStringConditionContext) ListStringOp() IListStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IListStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IListStringOpContext)
}

func (s *NegatedListStringConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *NegatedListStringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNegatedListStringCondition(s)
	}
}

func (s *NegatedListStringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNegatedListStringCondition(s)
	}
}

func (s *NegatedListStringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNegatedListStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegatedComparisonConditionContext struct {
	ConditionContext
}

func NewNegatedComparisonConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegatedComparisonConditionContext {
	var p = new(NegatedComparisonConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NegatedComparisonConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegatedComparisonConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *NegatedComparisonConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *NegatedComparisonConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *NegatedComparisonConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *NegatedComparisonConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *NegatedComparisonConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNegatedComparisonCondition(s)
	}
}

func (s *NegatedComparisonConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNegatedComparisonCondition(s)
	}
}

func (s *NegatedComparisonConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNegatedComparisonCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type AllFieldsComparisonConditionContext struct {
	ConditionContext
}

func NewAllFieldsComparisonConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllFieldsComparisonConditionContext {
	var p = new(AllFieldsComparisonConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *AllFieldsComparisonConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AllFieldsComparisonConditionContext) AllFieldList() IAllFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAllFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAllFieldListContext)
}

func (s *AllFieldsComparisonConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *AllFieldsComparisonConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *AllFieldsComparisonConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *AllFieldsComparisonConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAllFieldsComparisonCondition(s)
	}
}

func (s *AllFieldsComparisonConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAllFieldsComparisonCondition(s)
	}
}

func (s *AllFieldsComparisonConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAllFieldsComparisonCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegatedRegexMatchConditionContext struct {
	ConditionContext
}

func NewNegatedRegexMatchConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegatedRegexMatchConditionContext {
	var p = new(NegatedRegexMatchConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NegatedRegexMatchConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegatedRegexMatchConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *NegatedRegexMatchConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *NegatedRegexMatchConditionContext) RegexMatchOp() IRegexMatchOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRegexMatchOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRegexMatchOpContext)
}

func (s *NegatedRegexMatchConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *NegatedRegexMatchConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNegatedRegexMatchCondition(s)
	}
}

func (s *NegatedRegexMatchConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNegatedRegexMatchCondition(s)
	}
}

func (s *NegatedRegexMatchConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNegatedRegexMatchCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NotEqualListConditionContext struct {
	ConditionContext
}

func NewNotEqualListConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NotEqualListConditionContext {
	var p = new(NotEqualListConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NotEqualListConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NotEqualListConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *NotEqualListConditionContext) NEQ() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEQ, 0)
}

func (s *NotEqualListConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *NotEqualListConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNotEqualListCondition(s)
	}
}

func (s *NotEqualListConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNotEqualListCondition(s)
	}
}

func (s *NotEqualListConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNotEqualListCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type PostfixNegatedSetConditionContext struct {
	ConditionContext
}

func NewPostfixNegatedSetConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PostfixNegatedSetConditionContext {
	var p = new(PostfixNegatedSetConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *PostfixNegatedSetConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PostfixNegatedSetConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *PostfixNegatedSetConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *PostfixNegatedSetConditionContext) SetOp() ISetOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISetOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISetOpContext)
}

func (s *PostfixNegatedSetConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *PostfixNegatedSetConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterPostfixNegatedSetCondition(s)
	}
}

func (s *PostfixNegatedSetConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitPostfixNegatedSetCondition(s)
	}
}

func (s *PostfixNegatedSetConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitPostfixNegatedSetCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type ComparisonConditionContext struct {
	ConditionContext
}

func NewComparisonConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ComparisonConditionContext {
	var p = new(ComparisonConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *ComparisonConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ComparisonConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *ComparisonConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *ComparisonConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *ComparisonConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *ComparisonConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterComparisonCondition(s)
	}
}

func (s *ComparisonConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitComparisonCondition(s)
	}
}

func (s *ComparisonConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitComparisonCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type IpSetConditionContext struct {
	ConditionContext
}

func NewIpSetConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *IpSetConditionContext {
	var p = new(IpSetConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *IpSetConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IpSetConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *IpSetConditionContext) SetOp() ISetOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISetOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISetOpContext)
}

func (s *IpSetConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *IpSetConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterIpSetCondition(s)
	}
}

func (s *IpSetConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitIpSetCondition(s)
	}
}

func (s *IpSetConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitIpSetCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type PostfixNegatedStringConditionContext struct {
	ConditionContext
}

func NewPostfixNegatedStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PostfixNegatedStringConditionContext {
	var p = new(PostfixNegatedStringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *PostfixNegatedStringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PostfixNegatedStringConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *PostfixNegatedStringConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *PostfixNegatedStringConditionContext) StringOp() IStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStringOpContext)
}

func (s *PostfixNegatedStringConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *PostfixNegatedStringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterPostfixNegatedStringCondition(s)
	}
}

func (s *PostfixNegatedStringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitPostfixNegatedStringCondition(s)
	}
}

func (s *PostfixNegatedStringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitPostfixNegatedStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegatedSetConditionContext struct {
	ConditionContext
}

func NewNegatedSetConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegatedSetConditionContext {
	var p = new(NegatedSetConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NegatedSetConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegatedSetConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *NegatedSetConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *NegatedSetConditionContext) SetOp() ISetOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISetOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISetOpContext)
}

func (s *NegatedSetConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *NegatedSetConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNegatedSetCondition(s)
	}
}

func (s *NegatedSetConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNegatedSetCondition(s)
	}
}

func (s *NegatedSetConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNegatedSetCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type FieldExistsConditionContext struct {
	ConditionContext
}

func NewFieldExistsConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *FieldExistsConditionContext {
	var p = new(FieldExistsConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *FieldExistsConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FieldExistsConditionContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(LEQLParserIDENTIFIER, 0)
}

func (s *FieldExistsConditionContext) KEY_EXISTS() antlr.TerminalNode {
	return s.GetToken(LEQLParserKEY_EXISTS, 0)
}

func (s *FieldExistsConditionContext) NEGATIVE_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEGATIVE_BARE, 0)
}

func (s *FieldExistsConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterFieldExistsCondition(s)
	}
}

func (s *FieldExistsConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitFieldExistsCondition(s)
	}
}

func (s *FieldExistsConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitFieldExistsCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type PostfixNegatedComparisonConditionContext struct {
	ConditionContext
}

func NewPostfixNegatedComparisonConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PostfixNegatedComparisonConditionContext {
	var p = new(PostfixNegatedComparisonConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *PostfixNegatedComparisonConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PostfixNegatedComparisonConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *PostfixNegatedComparisonConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *PostfixNegatedComparisonConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *PostfixNegatedComparisonConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *PostfixNegatedComparisonConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *PostfixNegatedComparisonConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterPostfixNegatedComparisonCondition(s)
	}
}

func (s *PostfixNegatedComparisonConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitPostfixNegatedComparisonCondition(s)
	}
}

func (s *PostfixNegatedComparisonConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitPostfixNegatedComparisonCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type ListStringConditionContext struct {
	ConditionContext
}

func NewListStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ListStringConditionContext {
	var p = new(ListStringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *ListStringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ListStringConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *ListStringConditionContext) ListStringOp() IListStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IListStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IListStringOpContext)
}

func (s *ListStringConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *ListStringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterListStringCondition(s)
	}
}

func (s *ListStringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitListStringCondition(s)
	}
}

func (s *ListStringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitListStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type SetConditionContext struct {
	ConditionContext
}

func NewSetConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SetConditionContext {
	var p = new(SetConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *SetConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SetConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *SetConditionContext) SetOp() ISetOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISetOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISetOpContext)
}

func (s *SetConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *SetConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSetCondition(s)
	}
}

func (s *SetConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSetCondition(s)
	}
}

func (s *SetConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSetCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type PostfixNegatedRegexMatchConditionContext struct {
	ConditionContext
}

func NewPostfixNegatedRegexMatchConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PostfixNegatedRegexMatchConditionContext {
	var p = new(PostfixNegatedRegexMatchConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *PostfixNegatedRegexMatchConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PostfixNegatedRegexMatchConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *PostfixNegatedRegexMatchConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *PostfixNegatedRegexMatchConditionContext) RegexMatchOp() IRegexMatchOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRegexMatchOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRegexMatchOpContext)
}

func (s *PostfixNegatedRegexMatchConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *PostfixNegatedRegexMatchConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterPostfixNegatedRegexMatchCondition(s)
	}
}

func (s *PostfixNegatedRegexMatchConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitPostfixNegatedRegexMatchCondition(s)
	}
}

func (s *PostfixNegatedRegexMatchConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitPostfixNegatedRegexMatchCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type StringConditionContext struct {
	ConditionContext
}

func NewStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *StringConditionContext {
	var p = new(StringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *StringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StringConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *StringConditionContext) StringOp() IStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStringOpContext)
}

func (s *StringConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *StringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterStringCondition(s)
	}
}

func (s *StringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitStringCondition(s)
	}
}

func (s *StringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type AllFieldsStringConditionContext struct {
	ConditionContext
}

func NewAllFieldsStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllFieldsStringConditionContext {
	var p = new(AllFieldsStringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *AllFieldsStringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AllFieldsStringConditionContext) AllFieldList() IAllFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAllFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAllFieldListContext)
}

func (s *AllFieldsStringConditionContext) StringOp() IStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStringOpContext)
}

func (s *AllFieldsStringConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *AllFieldsStringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAllFieldsStringCondition(s)
	}
}

func (s *AllFieldsStringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAllFieldsStringCondition(s)
	}
}

func (s *AllFieldsStringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAllFieldsStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type NumberKeywordConditionContext struct {
	ConditionContext
}

func NewNumberKeywordConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NumberKeywordConditionContext {
	var p = new(NumberKeywordConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *NumberKeywordConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NumberKeywordConditionContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(LEQLParserNUMBER, 0)
}

func (s *NumberKeywordConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNumberKeywordCondition(s)
	}
}

func (s *NumberKeywordConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNumberKeywordCondition(s)
	}
}

func (s *NumberKeywordConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNumberKeywordCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type IpConditionContext struct {
	ConditionContext
}

func NewIpConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *IpConditionContext {
	var p = new(IpConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *IpConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IpConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *IpConditionContext) IpValue() IIpValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IIpValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IIpValueContext)
}

func (s *IpConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *IpConditionContext) BangOrderingOp() IBangOrderingOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBangOrderingOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBangOrderingOpContext)
}

func (s *IpConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterIpCondition(s)
	}
}

func (s *IpConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitIpCondition(s)
	}
}

func (s *IpConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitIpCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type PostfixNegatedListStringConditionContext struct {
	ConditionContext
}

func NewPostfixNegatedListStringConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PostfixNegatedListStringConditionContext {
	var p = new(PostfixNegatedListStringConditionContext)

	InitEmptyConditionContext(&p.ConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ConditionContext))

	return p
}

func (s *PostfixNegatedListStringConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PostfixNegatedListStringConditionContext) FieldList() IFieldListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldListContext)
}

func (s *PostfixNegatedListStringConditionContext) NOT() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOT, 0)
}

func (s *PostfixNegatedListStringConditionContext) ListStringOp() IListStringOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IListStringOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IListStringOpContext)
}

func (s *PostfixNegatedListStringConditionContext) ValueList() IValueListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListContext)
}

func (s *PostfixNegatedListStringConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterPostfixNegatedListStringCondition(s)
	}
}

func (s *PostfixNegatedListStringConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitPostfixNegatedListStringCondition(s)
	}
}

func (s *PostfixNegatedListStringConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitPostfixNegatedListStringCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) Condition() (localctx IConditionContext) {
	localctx = NewConditionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 14, LEQLParserRULE_condition)
	var _la int

	p.SetState(306)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 23, p.GetParserRuleContext()) {
	case 1:
		localctx = NewComparisonConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(169)
			p.FieldList()
		}
		p.SetState(172)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(170)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(171)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(174)
			p.Value()
		}

	case 2:
		localctx = NewRegexMatchConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(176)
			p.FieldList()
		}
		{
			p.SetState(177)
			p.RegexMatchOp()
		}
		{
			p.SetState(178)
			p.Value()
		}

	case 3:
		localctx = NewStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(180)
			p.FieldList()
		}
		{
			p.SetState(181)
			p.StringOp()
		}
		{
			p.SetState(182)
			p.Value()
		}

	case 4:
		localctx = NewSetConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(184)
			p.FieldList()
		}
		{
			p.SetState(185)
			p.SetOp()
		}
		{
			p.SetState(186)
			p.ValueList()
		}

	case 5:
		localctx = NewListStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(188)
			p.FieldList()
		}
		{
			p.SetState(189)
			p.ListStringOp()
		}
		{
			p.SetState(190)
			p.ValueList()
		}

	case 6:
		localctx = NewNotEqualListConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(192)
			p.FieldList()
		}
		{
			p.SetState(193)
			p.Match(LEQLParserNEQ)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(194)
			p.ValueList()
		}

	case 7:
		localctx = NewNegatedComparisonConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 7)
		{
			p.SetState(196)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(197)
			p.FieldList()
		}
		p.SetState(200)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(198)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(199)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(202)
			p.Value()
		}

	case 8:
		localctx = NewNegatedRegexMatchConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 8)
		{
			p.SetState(204)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(205)
			p.FieldList()
		}
		{
			p.SetState(206)
			p.RegexMatchOp()
		}
		{
			p.SetState(207)
			p.Value()
		}

	case 9:
		localctx = NewNegatedStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 9)
		{
			p.SetState(209)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(210)
			p.FieldList()
		}
		{
			p.SetState(211)
			p.StringOp()
		}
		{
			p.SetState(212)
			p.Value()
		}

	case 10:
		localctx = NewNegatedSetConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 10)
		{
			p.SetState(214)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(215)
			p.FieldList()
		}
		{
			p.SetState(216)
			p.SetOp()
		}
		{
			p.SetState(217)
			p.ValueList()
		}

	case 11:
		localctx = NewNegatedListStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 11)
		{
			p.SetState(219)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(220)
			p.FieldList()
		}
		{
			p.SetState(221)
			p.ListStringOp()
		}
		{
			p.SetState(222)
			p.ValueList()
		}

	case 12:
		localctx = NewPostfixNegatedComparisonConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 12)
		{
			p.SetState(224)
			p.FieldList()
		}
		{
			p.SetState(225)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(228)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(226)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(227)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(230)
			p.Value()
		}

	case 13:
		localctx = NewPostfixNegatedRegexMatchConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 13)
		{
			p.SetState(232)
			p.FieldList()
		}
		{
			p.SetState(233)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(234)
			p.RegexMatchOp()
		}
		{
			p.SetState(235)
			p.Value()
		}

	case 14:
		localctx = NewPostfixNegatedStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 14)
		{
			p.SetState(237)
			p.FieldList()
		}
		{
			p.SetState(238)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(239)
			p.StringOp()
		}
		{
			p.SetState(240)
			p.Value()
		}

	case 15:
		localctx = NewPostfixNegatedSetConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 15)
		{
			p.SetState(242)
			p.FieldList()
		}
		{
			p.SetState(243)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(244)
			p.SetOp()
		}
		{
			p.SetState(245)
			p.ValueList()
		}

	case 16:
		localctx = NewPostfixNegatedListStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 16)
		{
			p.SetState(247)
			p.FieldList()
		}
		{
			p.SetState(248)
			p.Match(LEQLParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(249)
			p.ListStringOp()
		}
		{
			p.SetState(250)
			p.ValueList()
		}

	case 17:
		localctx = NewNocaseConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 17)
		{
			p.SetState(252)
			p.FieldList()
		}
		p.SetState(255)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(253)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(254)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(257)
			p.NocaseValue()
		}

	case 18:
		localctx = NewIpConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 18)
		{
			p.SetState(259)
			p.FieldList()
		}
		p.SetState(262)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(260)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(261)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(264)
			p.IpValue()
		}

	case 19:
		localctx = NewIpSetConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 19)
		{
			p.SetState(266)
			p.FieldList()
		}
		{
			p.SetState(267)
			p.SetOp()
		}
		{
			p.SetState(268)
			p.ValueList()
		}

	case 20:
		localctx = NewAllFieldsComparisonConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 20)
		{
			p.SetState(270)
			p.AllFieldList()
		}
		p.SetState(273)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(271)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(272)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(275)
			p.Value()
		}

	case 21:
		localctx = NewAllFieldsIpConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 21)
		{
			p.SetState(277)
			p.AllFieldList()
		}
		p.SetState(280)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(278)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(279)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(282)
			p.IpValue()
		}

	case 22:
		localctx = NewAllFieldsSetConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 22)
		{
			p.SetState(284)
			p.AllFieldList()
		}
		{
			p.SetState(285)
			p.SetOp()
		}
		{
			p.SetState(286)
			p.ValueList()
		}

	case 23:
		localctx = NewAllFieldsStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 23)
		{
			p.SetState(288)
			p.AllFieldList()
		}
		{
			p.SetState(289)
			p.StringOp()
		}
		{
			p.SetState(290)
			p.Value()
		}

	case 24:
		localctx = NewAllFieldsListStringConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 24)
		{
			p.SetState(292)
			p.AllFieldList()
		}
		{
			p.SetState(293)
			p.ListStringOp()
		}
		{
			p.SetState(294)
			p.ValueList()
		}

	case 25:
		localctx = NewAllFieldsNocaseConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 25)
		{
			p.SetState(296)
			p.AllFieldList()
		}
		p.SetState(299)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case LEQLParserSTRICT_NEQ, LEQLParserNEQ, LEQLParserGTE, LEQLParserLTE, LEQLParserSTRICT_EQ, LEQLParserEQ, LEQLParserGT, LEQLParserLT:
			{
				p.SetState(297)
				p.ComparisonOp()
			}

		case LEQLParserBANG:
			{
				p.SetState(298)
				p.BangOrderingOp()
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(301)
			p.NocaseValue()
		}

	case 26:
		localctx = NewFieldExistsConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 26)
		{
			p.SetState(303)
			_la = p.GetTokenStream().LA(1)

			if !((int64((_la-77)) & ^0x3f) == 0 && ((int64(1)<<(_la-77))&137) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}

	case 27:
		localctx = NewNumberKeywordConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 27)
		{
			p.SetState(304)
			p.Match(LEQLParserNUMBER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 28:
		localctx = NewVariableConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 28)
		{
			p.SetState(305)
			p.Match(LEQLParserVARIABLE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IKeywordSearchContext is an interface to support dynamic dispatch.
type IKeywordSearchContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsKeywordSearchContext differentiates from other interfaces.
	IsKeywordSearchContext()
}

type KeywordSearchContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyKeywordSearchContext() *KeywordSearchContext {
	var p = new(KeywordSearchContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_keywordSearch
	return p
}

func InitEmptyKeywordSearchContext(p *KeywordSearchContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_keywordSearch
}

func (*KeywordSearchContext) IsKeywordSearchContext() {}

func NewKeywordSearchContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *KeywordSearchContext {
	var p = new(KeywordSearchContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_keywordSearch

	return p
}

func (s *KeywordSearchContext) GetParser() antlr.Parser { return s.parser }

func (s *KeywordSearchContext) CopyAll(ctx *KeywordSearchContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *KeywordSearchContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *KeywordSearchContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type TripleSingleQuotedKeywordContext struct {
	KeywordSearchContext
}

func NewTripleSingleQuotedKeywordContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TripleSingleQuotedKeywordContext {
	var p = new(TripleSingleQuotedKeywordContext)

	InitEmptyKeywordSearchContext(&p.KeywordSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*KeywordSearchContext))

	return p
}

func (s *TripleSingleQuotedKeywordContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TripleSingleQuotedKeywordContext) TRIPLE_SINGLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserTRIPLE_SINGLE_STRING, 0)
}

func (s *TripleSingleQuotedKeywordContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterTripleSingleQuotedKeyword(s)
	}
}

func (s *TripleSingleQuotedKeywordContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitTripleSingleQuotedKeyword(s)
	}
}

func (s *TripleSingleQuotedKeywordContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitTripleSingleQuotedKeyword(s)

	default:
		return t.VisitChildren(s)
	}
}

type SingleQuotedKeywordContext struct {
	KeywordSearchContext
}

func NewSingleQuotedKeywordContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SingleQuotedKeywordContext {
	var p = new(SingleQuotedKeywordContext)

	InitEmptyKeywordSearchContext(&p.KeywordSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*KeywordSearchContext))

	return p
}

func (s *SingleQuotedKeywordContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SingleQuotedKeywordContext) SINGLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserSINGLE_STRING, 0)
}

func (s *SingleQuotedKeywordContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSingleQuotedKeyword(s)
	}
}

func (s *SingleQuotedKeywordContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSingleQuotedKeyword(s)
	}
}

func (s *SingleQuotedKeywordContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSingleQuotedKeyword(s)

	default:
		return t.VisitChildren(s)
	}
}

type TripleDoubleQuotedKeywordContext struct {
	KeywordSearchContext
}

func NewTripleDoubleQuotedKeywordContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TripleDoubleQuotedKeywordContext {
	var p = new(TripleDoubleQuotedKeywordContext)

	InitEmptyKeywordSearchContext(&p.KeywordSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*KeywordSearchContext))

	return p
}

func (s *TripleDoubleQuotedKeywordContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TripleDoubleQuotedKeywordContext) TRIPLE_DOUBLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserTRIPLE_DOUBLE_STRING, 0)
}

func (s *TripleDoubleQuotedKeywordContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterTripleDoubleQuotedKeyword(s)
	}
}

func (s *TripleDoubleQuotedKeywordContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitTripleDoubleQuotedKeyword(s)
	}
}

func (s *TripleDoubleQuotedKeywordContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitTripleDoubleQuotedKeyword(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegativeBareKeywordContext struct {
	KeywordSearchContext
}

func NewNegativeBareKeywordContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegativeBareKeywordContext {
	var p = new(NegativeBareKeywordContext)

	InitEmptyKeywordSearchContext(&p.KeywordSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*KeywordSearchContext))

	return p
}

func (s *NegativeBareKeywordContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegativeBareKeywordContext) NEGATIVE_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEGATIVE_BARE, 0)
}

func (s *NegativeBareKeywordContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNegativeBareKeyword(s)
	}
}

func (s *NegativeBareKeywordContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNegativeBareKeyword(s)
	}
}

func (s *NegativeBareKeywordContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNegativeBareKeyword(s)

	default:
		return t.VisitChildren(s)
	}
}

type QuotedKeywordContext struct {
	KeywordSearchContext
}

func NewQuotedKeywordContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *QuotedKeywordContext {
	var p = new(QuotedKeywordContext)

	InitEmptyKeywordSearchContext(&p.KeywordSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*KeywordSearchContext))

	return p
}

func (s *QuotedKeywordContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *QuotedKeywordContext) DOUBLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserDOUBLE_STRING, 0)
}

func (s *QuotedKeywordContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterQuotedKeyword(s)
	}
}

func (s *QuotedKeywordContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitQuotedKeyword(s)
	}
}

func (s *QuotedKeywordContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitQuotedKeyword(s)

	default:
		return t.VisitChildren(s)
	}
}

type EscapedKeywordContext struct {
	KeywordSearchContext
}

func NewEscapedKeywordContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *EscapedKeywordContext {
	var p = new(EscapedKeywordContext)

	InitEmptyKeywordSearchContext(&p.KeywordSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*KeywordSearchContext))

	return p
}

func (s *EscapedKeywordContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EscapedKeywordContext) ESCAPED_BARE_VALUE() antlr.TerminalNode {
	return s.GetToken(LEQLParserESCAPED_BARE_VALUE, 0)
}

func (s *EscapedKeywordContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterEscapedKeyword(s)
	}
}

func (s *EscapedKeywordContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitEscapedKeyword(s)
	}
}

func (s *EscapedKeywordContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitEscapedKeyword(s)

	default:
		return t.VisitChildren(s)
	}
}

type LeadingHyphenKeywordContext struct {
	KeywordSearchContext
}

func NewLeadingHyphenKeywordContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LeadingHyphenKeywordContext {
	var p = new(LeadingHyphenKeywordContext)

	InitEmptyKeywordSearchContext(&p.KeywordSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*KeywordSearchContext))

	return p
}

func (s *LeadingHyphenKeywordContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LeadingHyphenKeywordContext) LEADING_HYPHEN_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLEADING_HYPHEN_BARE, 0)
}

func (s *LeadingHyphenKeywordContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterLeadingHyphenKeyword(s)
	}
}

func (s *LeadingHyphenKeywordContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitLeadingHyphenKeyword(s)
	}
}

func (s *LeadingHyphenKeywordContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitLeadingHyphenKeyword(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) KeywordSearch() (localctx IKeywordSearchContext) {
	localctx = NewKeywordSearchContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 16, LEQLParserRULE_keywordSearch)
	p.SetState(315)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case LEQLParserDOUBLE_STRING:
		localctx = NewQuotedKeywordContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(308)
			p.Match(LEQLParserDOUBLE_STRING)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case LEQLParserSINGLE_STRING:
		localctx = NewSingleQuotedKeywordContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(309)
			p.Match(LEQLParserSINGLE_STRING)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case LEQLParserTRIPLE_DOUBLE_STRING:
		localctx = NewTripleDoubleQuotedKeywordContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(310)
			p.Match(LEQLParserTRIPLE_DOUBLE_STRING)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case LEQLParserTRIPLE_SINGLE_STRING:
		localctx = NewTripleSingleQuotedKeywordContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(311)
			p.Match(LEQLParserTRIPLE_SINGLE_STRING)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case LEQLParserESCAPED_BARE_VALUE:
		localctx = NewEscapedKeywordContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(312)
			p.Match(LEQLParserESCAPED_BARE_VALUE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case LEQLParserNEGATIVE_BARE:
		localctx = NewNegativeBareKeywordContext(p, localctx)
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(313)
			p.Match(LEQLParserNEGATIVE_BARE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case LEQLParserLEADING_HYPHEN_BARE:
		localctx = NewLeadingHyphenKeywordContext(p, localctx)
		p.EnterOuterAlt(localctx, 7)
		{
			p.SetState(314)
			p.Match(LEQLParserLEADING_HYPHEN_BARE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IRegexSearchContext is an interface to support dynamic dispatch.
type IRegexSearchContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsRegexSearchContext differentiates from other interfaces.
	IsRegexSearchContext()
}

type RegexSearchContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyRegexSearchContext() *RegexSearchContext {
	var p = new(RegexSearchContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_regexSearch
	return p
}

func InitEmptyRegexSearchContext(p *RegexSearchContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_regexSearch
}

func (*RegexSearchContext) IsRegexSearchContext() {}

func NewRegexSearchContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RegexSearchContext {
	var p = new(RegexSearchContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_regexSearch

	return p
}

func (s *RegexSearchContext) GetParser() antlr.Parser { return s.parser }

func (s *RegexSearchContext) CopyAll(ctx *RegexSearchContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *RegexSearchContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RegexSearchContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type RegexPatternContext struct {
	RegexSearchContext
}

func NewRegexPatternContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *RegexPatternContext {
	var p = new(RegexPatternContext)

	InitEmptyRegexSearchContext(&p.RegexSearchContext)
	p.parser = parser
	p.CopyAll(ctx.(*RegexSearchContext))

	return p
}

func (s *RegexPatternContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RegexPatternContext) REGEX() antlr.TerminalNode {
	return s.GetToken(LEQLParserREGEX, 0)
}

func (s *RegexPatternContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterRegexPattern(s)
	}
}

func (s *RegexPatternContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitRegexPattern(s)
	}
}

func (s *RegexPatternContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitRegexPattern(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) RegexSearch() (localctx IRegexSearchContext) {
	localctx = NewRegexSearchContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 18, LEQLParserRULE_regexSearch)
	localctx = NewRegexPatternContext(p, localctx)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(317)
		p.Match(LEQLParserREGEX)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFieldListContext is an interface to support dynamic dispatch.
type IFieldListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllFieldName() []IFieldNameContext
	FieldName(i int) IFieldNameContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsFieldListContext differentiates from other interfaces.
	IsFieldListContext()
}

type FieldListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFieldListContext() *FieldListContext {
	var p = new(FieldListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_fieldList
	return p
}

func InitEmptyFieldListContext(p *FieldListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_fieldList
}

func (*FieldListContext) IsFieldListContext() {}

func NewFieldListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FieldListContext {
	var p = new(FieldListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_fieldList

	return p
}

func (s *FieldListContext) GetParser() antlr.Parser { return s.parser }

func (s *FieldListContext) AllFieldName() []IFieldNameContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFieldNameContext); ok {
			len++
		}
	}

	tst := make([]IFieldNameContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFieldNameContext); ok {
			tst[i] = t.(IFieldNameContext)
			i++
		}
	}

	return tst
}

func (s *FieldListContext) FieldName(i int) IFieldNameContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldNameContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldNameContext)
}

func (s *FieldListContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserCOMMA)
}

func (s *FieldListContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, i)
}

func (s *FieldListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FieldListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FieldListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterFieldList(s)
	}
}

func (s *FieldListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitFieldList(s)
	}
}

func (s *FieldListContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitFieldList(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) FieldList() (localctx IFieldListContext) {
	localctx = NewFieldListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 20, LEQLParserRULE_fieldList)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(319)
		p.FieldName()
	}
	p.SetState(324)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == LEQLParserCOMMA {
		{
			p.SetState(320)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(321)
			p.FieldName()
		}

		p.SetState(326)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAllFieldListContext is an interface to support dynamic dispatch.
type IAllFieldListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ALL_FUNC() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	AllFieldName() []IFieldNameContext
	FieldName(i int) IFieldNameContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode
	RPAREN() antlr.TerminalNode

	// IsAllFieldListContext differentiates from other interfaces.
	IsAllFieldListContext()
}

type AllFieldListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyAllFieldListContext() *AllFieldListContext {
	var p = new(AllFieldListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_allFieldList
	return p
}

func InitEmptyAllFieldListContext(p *AllFieldListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_allFieldList
}

func (*AllFieldListContext) IsAllFieldListContext() {}

func NewAllFieldListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AllFieldListContext {
	var p = new(AllFieldListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_allFieldList

	return p
}

func (s *AllFieldListContext) GetParser() antlr.Parser { return s.parser }

func (s *AllFieldListContext) ALL_FUNC() antlr.TerminalNode {
	return s.GetToken(LEQLParserALL_FUNC, 0)
}

func (s *AllFieldListContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *AllFieldListContext) AllFieldName() []IFieldNameContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFieldNameContext); ok {
			len++
		}
	}

	tst := make([]IFieldNameContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFieldNameContext); ok {
			tst[i] = t.(IFieldNameContext)
			i++
		}
	}

	return tst
}

func (s *AllFieldListContext) FieldName(i int) IFieldNameContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldNameContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldNameContext)
}

func (s *AllFieldListContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserCOMMA)
}

func (s *AllFieldListContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, i)
}

func (s *AllFieldListContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *AllFieldListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AllFieldListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *AllFieldListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterAllFieldList(s)
	}
}

func (s *AllFieldListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitAllFieldList(s)
	}
}

func (s *AllFieldListContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitAllFieldList(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) AllFieldList() (localctx IAllFieldListContext) {
	localctx = NewAllFieldListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 22, LEQLParserRULE_allFieldList)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(327)
		p.Match(LEQLParserALL_FUNC)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(328)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(329)
		p.FieldName()
	}
	{
		p.SetState(330)
		p.Match(LEQLParserCOMMA)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(331)
		p.FieldName()
	}
	p.SetState(336)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == LEQLParserCOMMA {
		{
			p.SetState(332)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(333)
			p.FieldName()
		}

		p.SetState(338)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(339)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFieldNameContext is an interface to support dynamic dispatch.
type IFieldNameContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IDENTIFIER() antlr.TerminalNode
	LEADING_HYPHEN_BARE() antlr.TerminalNode
	NEGATIVE_BARE() antlr.TerminalNode
	NUMBER() antlr.TerminalNode
	DOUBLE_STRING() antlr.TerminalNode
	SINGLE_STRING() antlr.TerminalNode
	IP_FUNC() antlr.TerminalNode
	ALL_FUNC() antlr.TerminalNode
	COUNT() antlr.TerminalNode
	BYTES() antlr.TerminalNode
	MIN() antlr.TerminalNode
	MAX() antlr.TerminalNode
	SUM() antlr.TerminalNode
	SD() antlr.TerminalNode
	FROM() antlr.TerminalNode
	LOOSE() antlr.TerminalNode

	// IsFieldNameContext differentiates from other interfaces.
	IsFieldNameContext()
}

type FieldNameContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFieldNameContext() *FieldNameContext {
	var p = new(FieldNameContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_fieldName
	return p
}

func InitEmptyFieldNameContext(p *FieldNameContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_fieldName
}

func (*FieldNameContext) IsFieldNameContext() {}

func NewFieldNameContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FieldNameContext {
	var p = new(FieldNameContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_fieldName

	return p
}

func (s *FieldNameContext) GetParser() antlr.Parser { return s.parser }

func (s *FieldNameContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(LEQLParserIDENTIFIER, 0)
}

func (s *FieldNameContext) LEADING_HYPHEN_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLEADING_HYPHEN_BARE, 0)
}

func (s *FieldNameContext) NEGATIVE_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEGATIVE_BARE, 0)
}

func (s *FieldNameContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(LEQLParserNUMBER, 0)
}

func (s *FieldNameContext) DOUBLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserDOUBLE_STRING, 0)
}

func (s *FieldNameContext) SINGLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserSINGLE_STRING, 0)
}

func (s *FieldNameContext) IP_FUNC() antlr.TerminalNode {
	return s.GetToken(LEQLParserIP_FUNC, 0)
}

func (s *FieldNameContext) ALL_FUNC() antlr.TerminalNode {
	return s.GetToken(LEQLParserALL_FUNC, 0)
}

func (s *FieldNameContext) COUNT() antlr.TerminalNode {
	return s.GetToken(LEQLParserCOUNT, 0)
}

func (s *FieldNameContext) BYTES() antlr.TerminalNode {
	return s.GetToken(LEQLParserBYTES, 0)
}

func (s *FieldNameContext) MIN() antlr.TerminalNode {
	return s.GetToken(LEQLParserMIN, 0)
}

func (s *FieldNameContext) MAX() antlr.TerminalNode {
	return s.GetToken(LEQLParserMAX, 0)
}

func (s *FieldNameContext) SUM() antlr.TerminalNode {
	return s.GetToken(LEQLParserSUM, 0)
}

func (s *FieldNameContext) SD() antlr.TerminalNode {
	return s.GetToken(LEQLParserSD, 0)
}

func (s *FieldNameContext) FROM() antlr.TerminalNode {
	return s.GetToken(LEQLParserFROM, 0)
}

func (s *FieldNameContext) LOOSE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLOOSE, 0)
}

func (s *FieldNameContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FieldNameContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FieldNameContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterFieldName(s)
	}
}

func (s *FieldNameContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitFieldName(s)
	}
}

func (s *FieldNameContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitFieldName(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) FieldName() (localctx IFieldNameContext) {
	localctx = NewFieldNameContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 24, LEQLParserRULE_fieldName)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(341)
		_la = p.GetTokenStream().LA(1)

		if !(((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&16911433729536) != 0) || ((int64((_la-72)) & ^0x3f) == 0 && ((int64(1)<<(_la-72))&12327) != 0)) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IComparisonOpContext is an interface to support dynamic dispatch.
type IComparisonOpContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	EQ() antlr.TerminalNode
	NEQ() antlr.TerminalNode
	STRICT_EQ() antlr.TerminalNode
	STRICT_NEQ() antlr.TerminalNode
	GT() antlr.TerminalNode
	GTE() antlr.TerminalNode
	LT() antlr.TerminalNode
	LTE() antlr.TerminalNode

	// IsComparisonOpContext differentiates from other interfaces.
	IsComparisonOpContext()
}

type ComparisonOpContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyComparisonOpContext() *ComparisonOpContext {
	var p = new(ComparisonOpContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_comparisonOp
	return p
}

func InitEmptyComparisonOpContext(p *ComparisonOpContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_comparisonOp
}

func (*ComparisonOpContext) IsComparisonOpContext() {}

func NewComparisonOpContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ComparisonOpContext {
	var p = new(ComparisonOpContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_comparisonOp

	return p
}

func (s *ComparisonOpContext) GetParser() antlr.Parser { return s.parser }

func (s *ComparisonOpContext) EQ() antlr.TerminalNode {
	return s.GetToken(LEQLParserEQ, 0)
}

func (s *ComparisonOpContext) NEQ() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEQ, 0)
}

func (s *ComparisonOpContext) STRICT_EQ() antlr.TerminalNode {
	return s.GetToken(LEQLParserSTRICT_EQ, 0)
}

func (s *ComparisonOpContext) STRICT_NEQ() antlr.TerminalNode {
	return s.GetToken(LEQLParserSTRICT_NEQ, 0)
}

func (s *ComparisonOpContext) GT() antlr.TerminalNode {
	return s.GetToken(LEQLParserGT, 0)
}

func (s *ComparisonOpContext) GTE() antlr.TerminalNode {
	return s.GetToken(LEQLParserGTE, 0)
}

func (s *ComparisonOpContext) LT() antlr.TerminalNode {
	return s.GetToken(LEQLParserLT, 0)
}

func (s *ComparisonOpContext) LTE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLTE, 0)
}

func (s *ComparisonOpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ComparisonOpContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ComparisonOpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterComparisonOp(s)
	}
}

func (s *ComparisonOpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitComparisonOp(s)
	}
}

func (s *ComparisonOpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitComparisonOp(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) ComparisonOp() (localctx IComparisonOpContext) {
	localctx = NewComparisonOpContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 26, LEQLParserRULE_comparisonOp)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(343)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&285134151407894528) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBangOrderingOpContext is an interface to support dynamic dispatch.
type IBangOrderingOpContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	BANG() antlr.TerminalNode
	GT() antlr.TerminalNode
	GTE() antlr.TerminalNode
	LT() antlr.TerminalNode
	LTE() antlr.TerminalNode

	// IsBangOrderingOpContext differentiates from other interfaces.
	IsBangOrderingOpContext()
}

type BangOrderingOpContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBangOrderingOpContext() *BangOrderingOpContext {
	var p = new(BangOrderingOpContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_bangOrderingOp
	return p
}

func InitEmptyBangOrderingOpContext(p *BangOrderingOpContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_bangOrderingOp
}

func (*BangOrderingOpContext) IsBangOrderingOpContext() {}

func NewBangOrderingOpContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BangOrderingOpContext {
	var p = new(BangOrderingOpContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_bangOrderingOp

	return p
}

func (s *BangOrderingOpContext) GetParser() antlr.Parser { return s.parser }

func (s *BangOrderingOpContext) BANG() antlr.TerminalNode {
	return s.GetToken(LEQLParserBANG, 0)
}

func (s *BangOrderingOpContext) GT() antlr.TerminalNode {
	return s.GetToken(LEQLParserGT, 0)
}

func (s *BangOrderingOpContext) GTE() antlr.TerminalNode {
	return s.GetToken(LEQLParserGTE, 0)
}

func (s *BangOrderingOpContext) LT() antlr.TerminalNode {
	return s.GetToken(LEQLParserLT, 0)
}

func (s *BangOrderingOpContext) LTE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLTE, 0)
}

func (s *BangOrderingOpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BangOrderingOpContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BangOrderingOpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterBangOrderingOp(s)
	}
}

func (s *BangOrderingOpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitBangOrderingOp(s)
	}
}

func (s *BangOrderingOpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitBangOrderingOp(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) BangOrderingOp() (localctx IBangOrderingOpContext) {
	localctx = NewBangOrderingOpContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 28, LEQLParserRULE_bangOrderingOp)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(345)
		p.Match(LEQLParserBANG)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(346)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&229683580995895296) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IRegexMatchOpContext is an interface to support dynamic dispatch.
type IRegexMatchOpContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	REGEX_EQ() antlr.TerminalNode
	REGEX_NEQ() antlr.TerminalNode

	// IsRegexMatchOpContext differentiates from other interfaces.
	IsRegexMatchOpContext()
}

type RegexMatchOpContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyRegexMatchOpContext() *RegexMatchOpContext {
	var p = new(RegexMatchOpContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_regexMatchOp
	return p
}

func InitEmptyRegexMatchOpContext(p *RegexMatchOpContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_regexMatchOp
}

func (*RegexMatchOpContext) IsRegexMatchOpContext() {}

func NewRegexMatchOpContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RegexMatchOpContext {
	var p = new(RegexMatchOpContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_regexMatchOp

	return p
}

func (s *RegexMatchOpContext) GetParser() antlr.Parser { return s.parser }

func (s *RegexMatchOpContext) REGEX_EQ() antlr.TerminalNode {
	return s.GetToken(LEQLParserREGEX_EQ, 0)
}

func (s *RegexMatchOpContext) REGEX_NEQ() antlr.TerminalNode {
	return s.GetToken(LEQLParserREGEX_NEQ, 0)
}

func (s *RegexMatchOpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RegexMatchOpContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *RegexMatchOpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterRegexMatchOp(s)
	}
}

func (s *RegexMatchOpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitRegexMatchOp(s)
	}
}

func (s *RegexMatchOpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitRegexMatchOp(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) RegexMatchOp() (localctx IRegexMatchOpContext) {
	localctx = NewRegexMatchOpContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 30, LEQLParserRULE_regexMatchOp)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(348)
		_la = p.GetTokenStream().LA(1)

		if !(_la == LEQLParserREGEX_NEQ || _la == LEQLParserREGEX_EQ) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IStringOpContext is an interface to support dynamic dispatch.
type IStringOpContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	CONTAINS_OP() antlr.TerminalNode
	ICONTAINS_OP() antlr.TerminalNode
	STARTS_WITH_OP() antlr.TerminalNode
	ISTARTS_WITH_OP() antlr.TerminalNode
	ENDS_WITH_OP() antlr.TerminalNode
	IENDS_WITH_OP() antlr.TerminalNode

	// IsStringOpContext differentiates from other interfaces.
	IsStringOpContext()
}

type StringOpContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyStringOpContext() *StringOpContext {
	var p = new(StringOpContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_stringOp
	return p
}

func InitEmptyStringOpContext(p *StringOpContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_stringOp
}

func (*StringOpContext) IsStringOpContext() {}

func NewStringOpContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *StringOpContext {
	var p = new(StringOpContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_stringOp

	return p
}

func (s *StringOpContext) GetParser() antlr.Parser { return s.parser }

func (s *StringOpContext) CONTAINS_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserCONTAINS_OP, 0)
}

func (s *StringOpContext) ICONTAINS_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserICONTAINS_OP, 0)
}

func (s *StringOpContext) STARTS_WITH_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserSTARTS_WITH_OP, 0)
}

func (s *StringOpContext) ISTARTS_WITH_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserISTARTS_WITH_OP, 0)
}

func (s *StringOpContext) ENDS_WITH_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserENDS_WITH_OP, 0)
}

func (s *StringOpContext) IENDS_WITH_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserIENDS_WITH_OP, 0)
}

func (s *StringOpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StringOpContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *StringOpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterStringOp(s)
	}
}

func (s *StringOpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitStringOp(s)
	}
}

func (s *StringOpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitStringOp(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) StringOp() (localctx IStringOpContext) {
	localctx = NewStringOpContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 32, LEQLParserRULE_stringOp)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(350)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&264241152) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISetOpContext is an interface to support dynamic dispatch.
type ISetOpContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IN_OP() antlr.TerminalNode
	IIN_OP() antlr.TerminalNode

	// IsSetOpContext differentiates from other interfaces.
	IsSetOpContext()
}

type SetOpContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySetOpContext() *SetOpContext {
	var p = new(SetOpContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_setOp
	return p
}

func InitEmptySetOpContext(p *SetOpContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_setOp
}

func (*SetOpContext) IsSetOpContext() {}

func NewSetOpContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SetOpContext {
	var p = new(SetOpContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_setOp

	return p
}

func (s *SetOpContext) GetParser() antlr.Parser { return s.parser }

func (s *SetOpContext) IN_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserIN_OP, 0)
}

func (s *SetOpContext) IIN_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserIIN_OP, 0)
}

func (s *SetOpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SetOpContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SetOpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSetOp(s)
	}
}

func (s *SetOpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSetOp(s)
	}
}

func (s *SetOpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSetOp(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) SetOp() (localctx ISetOpContext) {
	localctx = NewSetOpContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 34, LEQLParserRULE_setOp)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(352)
		_la = p.GetTokenStream().LA(1)

		if !(_la == LEQLParserIIN_OP || _la == LEQLParserIN_OP) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IListStringOpContext is an interface to support dynamic dispatch.
type IListStringOpContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	CONTAINS_ANY_OP() antlr.TerminalNode
	ICONTAINS_ANY_OP() antlr.TerminalNode
	CONTAINS_ALL_OP() antlr.TerminalNode
	ICONTAINS_ALL_OP() antlr.TerminalNode
	STARTS_WITH_ANY_OP() antlr.TerminalNode
	ISTARTS_WITH_ANY_OP() antlr.TerminalNode
	ENDS_WITH_ANY_OP() antlr.TerminalNode
	IENDS_WITH_ANY_OP() antlr.TerminalNode

	// IsListStringOpContext differentiates from other interfaces.
	IsListStringOpContext()
}

type ListStringOpContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyListStringOpContext() *ListStringOpContext {
	var p = new(ListStringOpContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_listStringOp
	return p
}

func InitEmptyListStringOpContext(p *ListStringOpContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_listStringOp
}

func (*ListStringOpContext) IsListStringOpContext() {}

func NewListStringOpContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ListStringOpContext {
	var p = new(ListStringOpContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_listStringOp

	return p
}

func (s *ListStringOpContext) GetParser() antlr.Parser { return s.parser }

func (s *ListStringOpContext) CONTAINS_ANY_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserCONTAINS_ANY_OP, 0)
}

func (s *ListStringOpContext) ICONTAINS_ANY_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserICONTAINS_ANY_OP, 0)
}

func (s *ListStringOpContext) CONTAINS_ALL_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserCONTAINS_ALL_OP, 0)
}

func (s *ListStringOpContext) ICONTAINS_ALL_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserICONTAINS_ALL_OP, 0)
}

func (s *ListStringOpContext) STARTS_WITH_ANY_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserSTARTS_WITH_ANY_OP, 0)
}

func (s *ListStringOpContext) ISTARTS_WITH_ANY_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserISTARTS_WITH_ANY_OP, 0)
}

func (s *ListStringOpContext) ENDS_WITH_ANY_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserENDS_WITH_ANY_OP, 0)
}

func (s *ListStringOpContext) IENDS_WITH_ANY_OP() antlr.TerminalNode {
	return s.GetToken(LEQLParserIENDS_WITH_ANY_OP, 0)
}

func (s *ListStringOpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ListStringOpContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ListStringOpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterListStringOp(s)
	}
}

func (s *ListStringOpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitListStringOp(s)
	}
}

func (s *ListStringOpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitListStringOp(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) ListStringOp() (localctx IListStringOpContext) {
	localctx = NewListStringOpContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 36, LEQLParserRULE_listStringOp)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(354)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&4177920) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IValueContext is an interface to support dynamic dispatch.
type IValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ESCAPED_BARE_VALUE() antlr.TerminalNode
	NEGATIVE_BARE() antlr.TerminalNode
	LEADING_HYPHEN_BARE() antlr.TerminalNode
	DOUBLE_STRING() antlr.TerminalNode
	SINGLE_STRING() antlr.TerminalNode
	TRIPLE_SINGLE_STRING() antlr.TerminalNode
	TRIPLE_DOUBLE_STRING() antlr.TerminalNode
	NUMBER() antlr.TerminalNode
	TIME_UNIT() antlr.TerminalNode
	REGEX() antlr.TerminalNode
	IP_CIDR() antlr.TerminalNode
	VARIABLE() antlr.TerminalNode
	IDENTIFIER() antlr.TerminalNode

	// IsValueContext differentiates from other interfaces.
	IsValueContext()
}

type ValueContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyValueContext() *ValueContext {
	var p = new(ValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_value
	return p
}

func InitEmptyValueContext(p *ValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_value
}

func (*ValueContext) IsValueContext() {}

func NewValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ValueContext {
	var p = new(ValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_value

	return p
}

func (s *ValueContext) GetParser() antlr.Parser { return s.parser }

func (s *ValueContext) ESCAPED_BARE_VALUE() antlr.TerminalNode {
	return s.GetToken(LEQLParserESCAPED_BARE_VALUE, 0)
}

func (s *ValueContext) NEGATIVE_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEGATIVE_BARE, 0)
}

func (s *ValueContext) LEADING_HYPHEN_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLEADING_HYPHEN_BARE, 0)
}

func (s *ValueContext) DOUBLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserDOUBLE_STRING, 0)
}

func (s *ValueContext) SINGLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserSINGLE_STRING, 0)
}

func (s *ValueContext) TRIPLE_SINGLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserTRIPLE_SINGLE_STRING, 0)
}

func (s *ValueContext) TRIPLE_DOUBLE_STRING() antlr.TerminalNode {
	return s.GetToken(LEQLParserTRIPLE_DOUBLE_STRING, 0)
}

func (s *ValueContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(LEQLParserNUMBER, 0)
}

func (s *ValueContext) TIME_UNIT() antlr.TerminalNode {
	return s.GetToken(LEQLParserTIME_UNIT, 0)
}

func (s *ValueContext) REGEX() antlr.TerminalNode {
	return s.GetToken(LEQLParserREGEX, 0)
}

func (s *ValueContext) IP_CIDR() antlr.TerminalNode {
	return s.GetToken(LEQLParserIP_CIDR, 0)
}

func (s *ValueContext) VARIABLE() antlr.TerminalNode {
	return s.GetToken(LEQLParserVARIABLE, 0)
}

func (s *ValueContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(LEQLParserIDENTIFIER, 0)
}

func (s *ValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterValue(s)
	}
}

func (s *ValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitValue(s)
	}
}

func (s *ValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) Value() (localctx IValueContext) {
	localctx = NewValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 38, LEQLParserRULE_value)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(356)
		_la = p.GetTokenStream().LA(1)

		if !((int64((_la-68)) & ^0x3f) == 0 && ((int64(1)<<(_la-68))&199679) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// INocaseValueContext is an interface to support dynamic dispatch.
type INocaseValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	NOCASE() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	Value() IValueContext
	RPAREN() antlr.TerminalNode

	// IsNocaseValueContext differentiates from other interfaces.
	IsNocaseValueContext()
}

type NocaseValueContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyNocaseValueContext() *NocaseValueContext {
	var p = new(NocaseValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_nocaseValue
	return p
}

func InitEmptyNocaseValueContext(p *NocaseValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_nocaseValue
}

func (*NocaseValueContext) IsNocaseValueContext() {}

func NewNocaseValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *NocaseValueContext {
	var p = new(NocaseValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_nocaseValue

	return p
}

func (s *NocaseValueContext) GetParser() antlr.Parser { return s.parser }

func (s *NocaseValueContext) NOCASE() antlr.TerminalNode {
	return s.GetToken(LEQLParserNOCASE, 0)
}

func (s *NocaseValueContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *NocaseValueContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *NocaseValueContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *NocaseValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NocaseValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *NocaseValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterNocaseValue(s)
	}
}

func (s *NocaseValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitNocaseValue(s)
	}
}

func (s *NocaseValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitNocaseValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) NocaseValue() (localctx INocaseValueContext) {
	localctx = NewNocaseValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 40, LEQLParserRULE_nocaseValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(358)
		p.Match(LEQLParserNOCASE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(359)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(360)
		p.Value()
	}
	{
		p.SetState(361)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IIpValueContext is an interface to support dynamic dispatch.
type IIpValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IP_FUNC() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	IP_CIDR() antlr.TerminalNode
	Value() IValueContext

	// IsIpValueContext differentiates from other interfaces.
	IsIpValueContext()
}

type IpValueContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyIpValueContext() *IpValueContext {
	var p = new(IpValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_ipValue
	return p
}

func InitEmptyIpValueContext(p *IpValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_ipValue
}

func (*IpValueContext) IsIpValueContext() {}

func NewIpValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *IpValueContext {
	var p = new(IpValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_ipValue

	return p
}

func (s *IpValueContext) GetParser() antlr.Parser { return s.parser }

func (s *IpValueContext) IP_FUNC() antlr.TerminalNode {
	return s.GetToken(LEQLParserIP_FUNC, 0)
}

func (s *IpValueContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *IpValueContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *IpValueContext) IP_CIDR() antlr.TerminalNode {
	return s.GetToken(LEQLParserIP_CIDR, 0)
}

func (s *IpValueContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *IpValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IpValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *IpValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterIpValue(s)
	}
}

func (s *IpValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitIpValue(s)
	}
}

func (s *IpValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitIpValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) IpValue() (localctx IIpValueContext) {
	localctx = NewIpValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 42, LEQLParserRULE_ipValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(363)
		p.Match(LEQLParserIP_FUNC)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(364)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(367)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 27, p.GetParserRuleContext()) {
	case 1:
		{
			p.SetState(365)
			p.Match(LEQLParserIP_CIDR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		{
			p.SetState(366)
			p.Value()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}
	{
		p.SetState(369)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IValueListContext is an interface to support dynamic dispatch.
type IValueListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LBRACKET() antlr.TerminalNode
	AllValueListItem() []IValueListItemContext
	ValueListItem(i int) IValueListItemContext
	RBRACKET() antlr.TerminalNode
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsValueListContext differentiates from other interfaces.
	IsValueListContext()
}

type ValueListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyValueListContext() *ValueListContext {
	var p = new(ValueListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_valueList
	return p
}

func InitEmptyValueListContext(p *ValueListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_valueList
}

func (*ValueListContext) IsValueListContext() {}

func NewValueListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ValueListContext {
	var p = new(ValueListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_valueList

	return p
}

func (s *ValueListContext) GetParser() antlr.Parser { return s.parser }

func (s *ValueListContext) LBRACKET() antlr.TerminalNode {
	return s.GetToken(LEQLParserLBRACKET, 0)
}

func (s *ValueListContext) AllValueListItem() []IValueListItemContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IValueListItemContext); ok {
			len++
		}
	}

	tst := make([]IValueListItemContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IValueListItemContext); ok {
			tst[i] = t.(IValueListItemContext)
			i++
		}
	}

	return tst
}

func (s *ValueListContext) ValueListItem(i int) IValueListItemContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueListItemContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueListItemContext)
}

func (s *ValueListContext) RBRACKET() antlr.TerminalNode {
	return s.GetToken(LEQLParserRBRACKET, 0)
}

func (s *ValueListContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserCOMMA)
}

func (s *ValueListContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, i)
}

func (s *ValueListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ValueListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ValueListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterValueList(s)
	}
}

func (s *ValueListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitValueList(s)
	}
}

func (s *ValueListContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitValueList(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) ValueList() (localctx IValueListContext) {
	localctx = NewValueListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 44, LEQLParserRULE_valueList)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(371)
		p.Match(LEQLParserLBRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(372)
		p.ValueListItem()
	}
	p.SetState(377)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == LEQLParserCOMMA {
		{
			p.SetState(373)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(374)
			p.ValueListItem()
		}

		p.SetState(379)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(380)
		p.Match(LEQLParserRBRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IValueListItemContext is an interface to support dynamic dispatch.
type IValueListItemContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IpValue() IIpValueContext
	Value() IValueContext

	// IsValueListItemContext differentiates from other interfaces.
	IsValueListItemContext()
}

type ValueListItemContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyValueListItemContext() *ValueListItemContext {
	var p = new(ValueListItemContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_valueListItem
	return p
}

func InitEmptyValueListItemContext(p *ValueListItemContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_valueListItem
}

func (*ValueListItemContext) IsValueListItemContext() {}

func NewValueListItemContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ValueListItemContext {
	var p = new(ValueListItemContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_valueListItem

	return p
}

func (s *ValueListItemContext) GetParser() antlr.Parser { return s.parser }

func (s *ValueListItemContext) IpValue() IIpValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IIpValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IIpValueContext)
}

func (s *ValueListItemContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *ValueListItemContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ValueListItemContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ValueListItemContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterValueListItem(s)
	}
}

func (s *ValueListItemContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitValueListItem(s)
	}
}

func (s *ValueListItemContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitValueListItem(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) ValueListItem() (localctx IValueListItemContext) {
	localctx = NewValueListItemContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 46, LEQLParserRULE_valueListItem)
	p.SetState(384)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case LEQLParserIP_FUNC:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(382)
			p.IpValue()
		}

	case LEQLParserIP_CIDR, LEQLParserREGEX, LEQLParserTRIPLE_SINGLE_STRING, LEQLParserTRIPLE_DOUBLE_STRING, LEQLParserDOUBLE_STRING, LEQLParserSINGLE_STRING, LEQLParserNUMBER, LEQLParserTIME_UNIT, LEQLParserVARIABLE, LEQLParserIDENTIFIER, LEQLParserESCAPED_BARE_VALUE, LEQLParserNEGATIVE_BARE, LEQLParserLEADING_HYPHEN_BARE:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(383)
			p.Value()
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IGroupbyClauseContext is an interface to support dynamic dispatch.
type IGroupbyClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	GROUPBY() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	AllFieldName() []IFieldNameContext
	FieldName(i int) IFieldNameContext
	RPAREN() antlr.TerminalNode
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsGroupbyClauseContext differentiates from other interfaces.
	IsGroupbyClauseContext()
}

type GroupbyClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyGroupbyClauseContext() *GroupbyClauseContext {
	var p = new(GroupbyClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_groupbyClause
	return p
}

func InitEmptyGroupbyClauseContext(p *GroupbyClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_groupbyClause
}

func (*GroupbyClauseContext) IsGroupbyClauseContext() {}

func NewGroupbyClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *GroupbyClauseContext {
	var p = new(GroupbyClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_groupbyClause

	return p
}

func (s *GroupbyClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *GroupbyClauseContext) GROUPBY() antlr.TerminalNode {
	return s.GetToken(LEQLParserGROUPBY, 0)
}

func (s *GroupbyClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *GroupbyClauseContext) AllFieldName() []IFieldNameContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFieldNameContext); ok {
			len++
		}
	}

	tst := make([]IFieldNameContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFieldNameContext); ok {
			tst[i] = t.(IFieldNameContext)
			i++
		}
	}

	return tst
}

func (s *GroupbyClauseContext) FieldName(i int) IFieldNameContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldNameContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldNameContext)
}

func (s *GroupbyClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *GroupbyClauseContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserCOMMA)
}

func (s *GroupbyClauseContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, i)
}

func (s *GroupbyClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *GroupbyClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *GroupbyClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterGroupbyClause(s)
	}
}

func (s *GroupbyClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitGroupbyClause(s)
	}
}

func (s *GroupbyClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitGroupbyClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) GroupbyClause() (localctx IGroupbyClauseContext) {
	localctx = NewGroupbyClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 48, LEQLParserRULE_groupbyClause)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(386)
		p.Match(LEQLParserGROUPBY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(387)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(388)
		p.FieldName()
	}
	p.SetState(393)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == LEQLParserCOMMA {
		{
			p.SetState(389)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(390)
			p.FieldName()
		}

		p.SetState(395)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(396)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IHavingClauseContext is an interface to support dynamic dispatch.
type IHavingClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	HAVING() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	HavingCondition() IHavingConditionContext
	RPAREN() antlr.TerminalNode

	// IsHavingClauseContext differentiates from other interfaces.
	IsHavingClauseContext()
}

type HavingClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyHavingClauseContext() *HavingClauseContext {
	var p = new(HavingClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_havingClause
	return p
}

func InitEmptyHavingClauseContext(p *HavingClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_havingClause
}

func (*HavingClauseContext) IsHavingClauseContext() {}

func NewHavingClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *HavingClauseContext {
	var p = new(HavingClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_havingClause

	return p
}

func (s *HavingClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *HavingClauseContext) HAVING() antlr.TerminalNode {
	return s.GetToken(LEQLParserHAVING, 0)
}

func (s *HavingClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *HavingClauseContext) HavingCondition() IHavingConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IHavingConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IHavingConditionContext)
}

func (s *HavingClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *HavingClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *HavingClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *HavingClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterHavingClause(s)
	}
}

func (s *HavingClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitHavingClause(s)
	}
}

func (s *HavingClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitHavingClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) HavingClause() (localctx IHavingClauseContext) {
	localctx = NewHavingClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 50, LEQLParserRULE_havingClause)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(398)
		p.Match(LEQLParserHAVING)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(399)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(400)
		p.HavingCondition()
	}
	{
		p.SetState(401)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IHavingConditionContext is an interface to support dynamic dispatch.
type IHavingConditionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	CalcFunction() ICalcFunctionContext
	ComparisonOp() IComparisonOpContext
	Value() IValueContext
	CalcFunctionWithField() ICalcFunctionWithFieldContext
	HavingPercentileFunction() IHavingPercentileFunctionContext

	// IsHavingConditionContext differentiates from other interfaces.
	IsHavingConditionContext()
}

type HavingConditionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyHavingConditionContext() *HavingConditionContext {
	var p = new(HavingConditionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_havingCondition
	return p
}

func InitEmptyHavingConditionContext(p *HavingConditionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_havingCondition
}

func (*HavingConditionContext) IsHavingConditionContext() {}

func NewHavingConditionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *HavingConditionContext {
	var p = new(HavingConditionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_havingCondition

	return p
}

func (s *HavingConditionContext) GetParser() antlr.Parser { return s.parser }

func (s *HavingConditionContext) CalcFunction() ICalcFunctionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICalcFunctionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICalcFunctionContext)
}

func (s *HavingConditionContext) ComparisonOp() IComparisonOpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOpContext)
}

func (s *HavingConditionContext) Value() IValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueContext)
}

func (s *HavingConditionContext) CalcFunctionWithField() ICalcFunctionWithFieldContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICalcFunctionWithFieldContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICalcFunctionWithFieldContext)
}

func (s *HavingConditionContext) HavingPercentileFunction() IHavingPercentileFunctionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IHavingPercentileFunctionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IHavingPercentileFunctionContext)
}

func (s *HavingConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *HavingConditionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *HavingConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterHavingCondition(s)
	}
}

func (s *HavingConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitHavingCondition(s)
	}
}

func (s *HavingConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitHavingCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) HavingCondition() (localctx IHavingConditionContext) {
	localctx = NewHavingConditionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 52, LEQLParserRULE_havingCondition)
	p.SetState(415)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 31, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(403)
			p.CalcFunction()
		}
		{
			p.SetState(404)
			p.ComparisonOp()
		}
		{
			p.SetState(405)
			p.Value()
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(407)
			p.CalcFunctionWithField()
		}
		{
			p.SetState(408)
			p.ComparisonOp()
		}
		{
			p.SetState(409)
			p.Value()
		}

	case 3:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(411)
			p.HavingPercentileFunction()
		}
		{
			p.SetState(412)
			p.ComparisonOp()
		}
		{
			p.SetState(413)
			p.Value()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IHavingPercentileFunctionContext is an interface to support dynamic dispatch.
type IHavingPercentileFunctionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LPAREN() antlr.TerminalNode
	NUMBER() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	COLON() antlr.TerminalNode
	FieldName() IFieldNameContext
	PERCENTILE() antlr.TerminalNode
	PCTL() antlr.TerminalNode

	// IsHavingPercentileFunctionContext differentiates from other interfaces.
	IsHavingPercentileFunctionContext()
}

type HavingPercentileFunctionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyHavingPercentileFunctionContext() *HavingPercentileFunctionContext {
	var p = new(HavingPercentileFunctionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_havingPercentileFunction
	return p
}

func InitEmptyHavingPercentileFunctionContext(p *HavingPercentileFunctionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_havingPercentileFunction
}

func (*HavingPercentileFunctionContext) IsHavingPercentileFunctionContext() {}

func NewHavingPercentileFunctionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *HavingPercentileFunctionContext {
	var p = new(HavingPercentileFunctionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_havingPercentileFunction

	return p
}

func (s *HavingPercentileFunctionContext) GetParser() antlr.Parser { return s.parser }

func (s *HavingPercentileFunctionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *HavingPercentileFunctionContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(LEQLParserNUMBER, 0)
}

func (s *HavingPercentileFunctionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *HavingPercentileFunctionContext) COLON() antlr.TerminalNode {
	return s.GetToken(LEQLParserCOLON, 0)
}

func (s *HavingPercentileFunctionContext) FieldName() IFieldNameContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldNameContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldNameContext)
}

func (s *HavingPercentileFunctionContext) PERCENTILE() antlr.TerminalNode {
	return s.GetToken(LEQLParserPERCENTILE, 0)
}

func (s *HavingPercentileFunctionContext) PCTL() antlr.TerminalNode {
	return s.GetToken(LEQLParserPCTL, 0)
}

func (s *HavingPercentileFunctionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *HavingPercentileFunctionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *HavingPercentileFunctionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterHavingPercentileFunction(s)
	}
}

func (s *HavingPercentileFunctionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitHavingPercentileFunction(s)
	}
}

func (s *HavingPercentileFunctionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitHavingPercentileFunction(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) HavingPercentileFunction() (localctx IHavingPercentileFunctionContext) {
	localctx = NewHavingPercentileFunctionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 54, LEQLParserRULE_havingPercentileFunction)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(417)
		_la = p.GetTokenStream().LA(1)

		if !(_la == LEQLParserPERCENTILE || _la == LEQLParserPCTL) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}
	{
		p.SetState(418)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(419)
		p.Match(LEQLParserNUMBER)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(420)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(421)
		p.Match(LEQLParserCOLON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(422)
		p.FieldName()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICalculateClauseContext is an interface to support dynamic dispatch.
type ICalculateClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	CALCULATE() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	CalcExpr() ICalcExprContext
	RPAREN() antlr.TerminalNode

	// IsCalculateClauseContext differentiates from other interfaces.
	IsCalculateClauseContext()
}

type CalculateClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyCalculateClauseContext() *CalculateClauseContext {
	var p = new(CalculateClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calculateClause
	return p
}

func InitEmptyCalculateClauseContext(p *CalculateClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calculateClause
}

func (*CalculateClauseContext) IsCalculateClauseContext() {}

func NewCalculateClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CalculateClauseContext {
	var p = new(CalculateClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_calculateClause

	return p
}

func (s *CalculateClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *CalculateClauseContext) CALCULATE() antlr.TerminalNode {
	return s.GetToken(LEQLParserCALCULATE, 0)
}

func (s *CalculateClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *CalculateClauseContext) CalcExpr() ICalcExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICalcExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICalcExprContext)
}

func (s *CalculateClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *CalculateClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CalculateClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CalculateClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterCalculateClause(s)
	}
}

func (s *CalculateClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitCalculateClause(s)
	}
}

func (s *CalculateClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitCalculateClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) CalculateClause() (localctx ICalculateClauseContext) {
	localctx = NewCalculateClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 56, LEQLParserRULE_calculateClause)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(424)
		p.Match(LEQLParserCALCULATE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(425)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(426)
		p.CalcExpr()
	}
	{
		p.SetState(427)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICalcExprContext is an interface to support dynamic dispatch.
type ICalcExprContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	CalcFunction() ICalcFunctionContext
	CalcFunctionWithField() ICalcFunctionWithFieldContext
	PercentileFunction() IPercentileFunctionContext

	// IsCalcExprContext differentiates from other interfaces.
	IsCalcExprContext()
}

type CalcExprContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyCalcExprContext() *CalcExprContext {
	var p = new(CalcExprContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calcExpr
	return p
}

func InitEmptyCalcExprContext(p *CalcExprContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calcExpr
}

func (*CalcExprContext) IsCalcExprContext() {}

func NewCalcExprContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CalcExprContext {
	var p = new(CalcExprContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_calcExpr

	return p
}

func (s *CalcExprContext) GetParser() antlr.Parser { return s.parser }

func (s *CalcExprContext) CalcFunction() ICalcFunctionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICalcFunctionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICalcFunctionContext)
}

func (s *CalcExprContext) CalcFunctionWithField() ICalcFunctionWithFieldContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICalcFunctionWithFieldContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICalcFunctionWithFieldContext)
}

func (s *CalcExprContext) PercentileFunction() IPercentileFunctionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IPercentileFunctionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IPercentileFunctionContext)
}

func (s *CalcExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CalcExprContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CalcExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterCalcExpr(s)
	}
}

func (s *CalcExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitCalcExpr(s)
	}
}

func (s *CalcExprContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitCalcExpr(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) CalcExpr() (localctx ICalcExprContext) {
	localctx = NewCalcExprContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 58, LEQLParserRULE_calcExpr)
	p.SetState(432)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 32, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(429)
			p.CalcFunction()
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(430)
			p.CalcFunctionWithField()
		}

	case 3:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(431)
			p.PercentileFunction()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICalcFunctionContext is an interface to support dynamic dispatch.
type ICalcFunctionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	COUNT() antlr.TerminalNode
	BYTES() antlr.TerminalNode

	// IsCalcFunctionContext differentiates from other interfaces.
	IsCalcFunctionContext()
}

type CalcFunctionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyCalcFunctionContext() *CalcFunctionContext {
	var p = new(CalcFunctionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calcFunction
	return p
}

func InitEmptyCalcFunctionContext(p *CalcFunctionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calcFunction
}

func (*CalcFunctionContext) IsCalcFunctionContext() {}

func NewCalcFunctionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CalcFunctionContext {
	var p = new(CalcFunctionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_calcFunction

	return p
}

func (s *CalcFunctionContext) GetParser() antlr.Parser { return s.parser }

func (s *CalcFunctionContext) COUNT() antlr.TerminalNode {
	return s.GetToken(LEQLParserCOUNT, 0)
}

func (s *CalcFunctionContext) BYTES() antlr.TerminalNode {
	return s.GetToken(LEQLParserBYTES, 0)
}

func (s *CalcFunctionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CalcFunctionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CalcFunctionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterCalcFunction(s)
	}
}

func (s *CalcFunctionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitCalcFunction(s)
	}
}

func (s *CalcFunctionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitCalcFunction(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) CalcFunction() (localctx ICalcFunctionContext) {
	localctx = NewCalcFunctionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 60, LEQLParserRULE_calcFunction)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(434)
		_la = p.GetTokenStream().LA(1)

		if !(_la == LEQLParserCOUNT || _la == LEQLParserBYTES) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICalcFunctionWithFieldContext is an interface to support dynamic dispatch.
type ICalcFunctionWithFieldContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	COLON() antlr.TerminalNode
	FieldName() IFieldNameContext
	SUM() antlr.TerminalNode
	AVERAGE() antlr.TerminalNode
	UNIQUE() antlr.TerminalNode
	MIN() antlr.TerminalNode
	MAX() antlr.TerminalNode
	STANDARDDEVIATION() antlr.TerminalNode
	SD() antlr.TerminalNode
	COUNT() antlr.TerminalNode
	BYTES() antlr.TerminalNode

	// IsCalcFunctionWithFieldContext differentiates from other interfaces.
	IsCalcFunctionWithFieldContext()
}

type CalcFunctionWithFieldContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyCalcFunctionWithFieldContext() *CalcFunctionWithFieldContext {
	var p = new(CalcFunctionWithFieldContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calcFunctionWithField
	return p
}

func InitEmptyCalcFunctionWithFieldContext(p *CalcFunctionWithFieldContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_calcFunctionWithField
}

func (*CalcFunctionWithFieldContext) IsCalcFunctionWithFieldContext() {}

func NewCalcFunctionWithFieldContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CalcFunctionWithFieldContext {
	var p = new(CalcFunctionWithFieldContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_calcFunctionWithField

	return p
}

func (s *CalcFunctionWithFieldContext) GetParser() antlr.Parser { return s.parser }

func (s *CalcFunctionWithFieldContext) COLON() antlr.TerminalNode {
	return s.GetToken(LEQLParserCOLON, 0)
}

func (s *CalcFunctionWithFieldContext) FieldName() IFieldNameContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldNameContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldNameContext)
}

func (s *CalcFunctionWithFieldContext) SUM() antlr.TerminalNode {
	return s.GetToken(LEQLParserSUM, 0)
}

func (s *CalcFunctionWithFieldContext) AVERAGE() antlr.TerminalNode {
	return s.GetToken(LEQLParserAVERAGE, 0)
}

func (s *CalcFunctionWithFieldContext) UNIQUE() antlr.TerminalNode {
	return s.GetToken(LEQLParserUNIQUE, 0)
}

func (s *CalcFunctionWithFieldContext) MIN() antlr.TerminalNode {
	return s.GetToken(LEQLParserMIN, 0)
}

func (s *CalcFunctionWithFieldContext) MAX() antlr.TerminalNode {
	return s.GetToken(LEQLParserMAX, 0)
}

func (s *CalcFunctionWithFieldContext) STANDARDDEVIATION() antlr.TerminalNode {
	return s.GetToken(LEQLParserSTANDARDDEVIATION, 0)
}

func (s *CalcFunctionWithFieldContext) SD() antlr.TerminalNode {
	return s.GetToken(LEQLParserSD, 0)
}

func (s *CalcFunctionWithFieldContext) COUNT() antlr.TerminalNode {
	return s.GetToken(LEQLParserCOUNT, 0)
}

func (s *CalcFunctionWithFieldContext) BYTES() antlr.TerminalNode {
	return s.GetToken(LEQLParserBYTES, 0)
}

func (s *CalcFunctionWithFieldContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CalcFunctionWithFieldContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CalcFunctionWithFieldContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterCalcFunctionWithField(s)
	}
}

func (s *CalcFunctionWithFieldContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitCalcFunctionWithField(s)
	}
}

func (s *CalcFunctionWithFieldContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitCalcFunctionWithField(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) CalcFunctionWithField() (localctx ICalcFunctionWithFieldContext) {
	localctx = NewCalcFunctionWithFieldContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 62, LEQLParserRULE_calcFunctionWithField)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(436)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&17016660426752) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}
	{
		p.SetState(437)
		p.Match(LEQLParserCOLON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(438)
		p.FieldName()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IPercentileFunctionContext is an interface to support dynamic dispatch.
type IPercentileFunctionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LPAREN() antlr.TerminalNode
	NUMBER() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	PERCENTILE() antlr.TerminalNode
	PCTL() antlr.TerminalNode
	COLON() antlr.TerminalNode
	FieldName() IFieldNameContext

	// IsPercentileFunctionContext differentiates from other interfaces.
	IsPercentileFunctionContext()
}

type PercentileFunctionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyPercentileFunctionContext() *PercentileFunctionContext {
	var p = new(PercentileFunctionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_percentileFunction
	return p
}

func InitEmptyPercentileFunctionContext(p *PercentileFunctionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_percentileFunction
}

func (*PercentileFunctionContext) IsPercentileFunctionContext() {}

func NewPercentileFunctionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *PercentileFunctionContext {
	var p = new(PercentileFunctionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_percentileFunction

	return p
}

func (s *PercentileFunctionContext) GetParser() antlr.Parser { return s.parser }

func (s *PercentileFunctionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *PercentileFunctionContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(LEQLParserNUMBER, 0)
}

func (s *PercentileFunctionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *PercentileFunctionContext) PERCENTILE() antlr.TerminalNode {
	return s.GetToken(LEQLParserPERCENTILE, 0)
}

func (s *PercentileFunctionContext) PCTL() antlr.TerminalNode {
	return s.GetToken(LEQLParserPCTL, 0)
}

func (s *PercentileFunctionContext) COLON() antlr.TerminalNode {
	return s.GetToken(LEQLParserCOLON, 0)
}

func (s *PercentileFunctionContext) FieldName() IFieldNameContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFieldNameContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFieldNameContext)
}

func (s *PercentileFunctionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PercentileFunctionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *PercentileFunctionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterPercentileFunction(s)
	}
}

func (s *PercentileFunctionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitPercentileFunction(s)
	}
}

func (s *PercentileFunctionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitPercentileFunction(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) PercentileFunction() (localctx IPercentileFunctionContext) {
	localctx = NewPercentileFunctionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 64, LEQLParserRULE_percentileFunction)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(440)
		_la = p.GetTokenStream().LA(1)

		if !(_la == LEQLParserPERCENTILE || _la == LEQLParserPCTL) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}
	{
		p.SetState(441)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(442)
		p.Match(LEQLParserNUMBER)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(443)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(446)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == LEQLParserCOLON {
		{
			p.SetState(444)
			p.Match(LEQLParserCOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(445)
			p.FieldName()
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISortClauseContext is an interface to support dynamic dispatch.
type ISortClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	SORT() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	AllSortSpec() []ISortSpecContext
	SortSpec(i int) ISortSpecContext
	RPAREN() antlr.TerminalNode
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsSortClauseContext differentiates from other interfaces.
	IsSortClauseContext()
}

type SortClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySortClauseContext() *SortClauseContext {
	var p = new(SortClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_sortClause
	return p
}

func InitEmptySortClauseContext(p *SortClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_sortClause
}

func (*SortClauseContext) IsSortClauseContext() {}

func NewSortClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SortClauseContext {
	var p = new(SortClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_sortClause

	return p
}

func (s *SortClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *SortClauseContext) SORT() antlr.TerminalNode {
	return s.GetToken(LEQLParserSORT, 0)
}

func (s *SortClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *SortClauseContext) AllSortSpec() []ISortSpecContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ISortSpecContext); ok {
			len++
		}
	}

	tst := make([]ISortSpecContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ISortSpecContext); ok {
			tst[i] = t.(ISortSpecContext)
			i++
		}
	}

	return tst
}

func (s *SortClauseContext) SortSpec(i int) ISortSpecContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISortSpecContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISortSpecContext)
}

func (s *SortClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *SortClauseContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserCOMMA)
}

func (s *SortClauseContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, i)
}

func (s *SortClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SortClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SortClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSortClause(s)
	}
}

func (s *SortClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSortClause(s)
	}
}

func (s *SortClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSortClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) SortClause() (localctx ISortClauseContext) {
	localctx = NewSortClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 66, LEQLParserRULE_sortClause)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(448)
		p.Match(LEQLParserSORT)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(449)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(450)
		p.SortSpec()
	}
	p.SetState(455)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == LEQLParserCOMMA {
		{
			p.SetState(451)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(452)
			p.SortSpec()
		}

		p.SetState(457)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(458)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISortSpecContext is an interface to support dynamic dispatch.
type ISortSpecContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	SortDirection() ISortDirectionContext
	HASH() antlr.TerminalNode
	IDENTIFIER() antlr.TerminalNode
	LEADING_HYPHEN_BARE() antlr.TerminalNode
	NEGATIVE_BARE() antlr.TerminalNode

	// IsSortSpecContext differentiates from other interfaces.
	IsSortSpecContext()
}

type SortSpecContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySortSpecContext() *SortSpecContext {
	var p = new(SortSpecContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_sortSpec
	return p
}

func InitEmptySortSpecContext(p *SortSpecContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_sortSpec
}

func (*SortSpecContext) IsSortSpecContext() {}

func NewSortSpecContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SortSpecContext {
	var p = new(SortSpecContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_sortSpec

	return p
}

func (s *SortSpecContext) GetParser() antlr.Parser { return s.parser }

func (s *SortSpecContext) SortDirection() ISortDirectionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISortDirectionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISortDirectionContext)
}

func (s *SortSpecContext) HASH() antlr.TerminalNode {
	return s.GetToken(LEQLParserHASH, 0)
}

func (s *SortSpecContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(LEQLParserIDENTIFIER, 0)
}

func (s *SortSpecContext) LEADING_HYPHEN_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserLEADING_HYPHEN_BARE, 0)
}

func (s *SortSpecContext) NEGATIVE_BARE() antlr.TerminalNode {
	return s.GetToken(LEQLParserNEGATIVE_BARE, 0)
}

func (s *SortSpecContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SortSpecContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SortSpecContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSortSpec(s)
	}
}

func (s *SortSpecContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSortSpec(s)
	}
}

func (s *SortSpecContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSortSpec(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) SortSpec() (localctx ISortSpecContext) {
	localctx = NewSortSpecContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 68, LEQLParserRULE_sortSpec)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(460)
		p.SortDirection()
	}
	p.SetState(464)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	switch p.GetTokenStream().LA(1) {
	case LEQLParserHASH:
		{
			p.SetState(461)
			p.Match(LEQLParserHASH)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(462)
			_la = p.GetTokenStream().LA(1)

			if !((int64((_la-77)) & ^0x3f) == 0 && ((int64(1)<<(_la-77))&385) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}

	case LEQLParserIDENTIFIER, LEQLParserNEGATIVE_BARE, LEQLParserLEADING_HYPHEN_BARE:
		{
			p.SetState(463)
			_la = p.GetTokenStream().LA(1)

			if !((int64((_la-77)) & ^0x3f) == 0 && ((int64(1)<<(_la-77))&385) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}

	case LEQLParserRPAREN, LEQLParserCOMMA:

	default:
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISortDirectionContext is an interface to support dynamic dispatch.
type ISortDirectionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ASC() antlr.TerminalNode
	ASCENDING() antlr.TerminalNode
	DESC() antlr.TerminalNode
	DESCENDING() antlr.TerminalNode

	// IsSortDirectionContext differentiates from other interfaces.
	IsSortDirectionContext()
}

type SortDirectionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySortDirectionContext() *SortDirectionContext {
	var p = new(SortDirectionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_sortDirection
	return p
}

func InitEmptySortDirectionContext(p *SortDirectionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_sortDirection
}

func (*SortDirectionContext) IsSortDirectionContext() {}

func NewSortDirectionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SortDirectionContext {
	var p = new(SortDirectionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_sortDirection

	return p
}

func (s *SortDirectionContext) GetParser() antlr.Parser { return s.parser }

func (s *SortDirectionContext) ASC() antlr.TerminalNode {
	return s.GetToken(LEQLParserASC, 0)
}

func (s *SortDirectionContext) ASCENDING() antlr.TerminalNode {
	return s.GetToken(LEQLParserASCENDING, 0)
}

func (s *SortDirectionContext) DESC() antlr.TerminalNode {
	return s.GetToken(LEQLParserDESC, 0)
}

func (s *SortDirectionContext) DESCENDING() antlr.TerminalNode {
	return s.GetToken(LEQLParserDESCENDING, 0)
}

func (s *SortDirectionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SortDirectionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SortDirectionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterSortDirection(s)
	}
}

func (s *SortDirectionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitSortDirection(s)
	}
}

func (s *SortDirectionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitSortDirection(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) SortDirection() (localctx ISortDirectionContext) {
	localctx = NewSortDirectionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 70, LEQLParserRULE_sortDirection)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(466)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&263882790666240) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ILimitClauseContext is an interface to support dynamic dispatch.
type ILimitClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LIMIT() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	AllNUMBER() []antlr.TerminalNode
	NUMBER(i int) antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsLimitClauseContext differentiates from other interfaces.
	IsLimitClauseContext()
}

type LimitClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLimitClauseContext() *LimitClauseContext {
	var p = new(LimitClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_limitClause
	return p
}

func InitEmptyLimitClauseContext(p *LimitClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_limitClause
}

func (*LimitClauseContext) IsLimitClauseContext() {}

func NewLimitClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LimitClauseContext {
	var p = new(LimitClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_limitClause

	return p
}

func (s *LimitClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *LimitClauseContext) LIMIT() antlr.TerminalNode {
	return s.GetToken(LEQLParserLIMIT, 0)
}

func (s *LimitClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *LimitClauseContext) AllNUMBER() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserNUMBER)
}

func (s *LimitClauseContext) NUMBER(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserNUMBER, i)
}

func (s *LimitClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *LimitClauseContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(LEQLParserCOMMA)
}

func (s *LimitClauseContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(LEQLParserCOMMA, i)
}

func (s *LimitClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LimitClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LimitClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterLimitClause(s)
	}
}

func (s *LimitClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitLimitClause(s)
	}
}

func (s *LimitClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitLimitClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) LimitClause() (localctx ILimitClauseContext) {
	localctx = NewLimitClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 72, LEQLParserRULE_limitClause)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(468)
		p.Match(LEQLParserLIMIT)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(469)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(470)
		p.Match(LEQLParserNUMBER)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(475)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == LEQLParserCOMMA {
		{
			p.SetState(471)
			p.Match(LEQLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(472)
			p.Match(LEQLParserNUMBER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

		p.SetState(477)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(478)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ITimesliceClauseContext is an interface to support dynamic dispatch.
type ITimesliceClauseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	TIMESLICE() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	NUMBER() antlr.TerminalNode
	TIME_UNIT() antlr.TerminalNode

	// IsTimesliceClauseContext differentiates from other interfaces.
	IsTimesliceClauseContext()
}

type TimesliceClauseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyTimesliceClauseContext() *TimesliceClauseContext {
	var p = new(TimesliceClauseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_timesliceClause
	return p
}

func InitEmptyTimesliceClauseContext(p *TimesliceClauseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = LEQLParserRULE_timesliceClause
}

func (*TimesliceClauseContext) IsTimesliceClauseContext() {}

func NewTimesliceClauseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TimesliceClauseContext {
	var p = new(TimesliceClauseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = LEQLParserRULE_timesliceClause

	return p
}

func (s *TimesliceClauseContext) GetParser() antlr.Parser { return s.parser }

func (s *TimesliceClauseContext) TIMESLICE() antlr.TerminalNode {
	return s.GetToken(LEQLParserTIMESLICE, 0)
}

func (s *TimesliceClauseContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserLPAREN, 0)
}

func (s *TimesliceClauseContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(LEQLParserRPAREN, 0)
}

func (s *TimesliceClauseContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(LEQLParserNUMBER, 0)
}

func (s *TimesliceClauseContext) TIME_UNIT() antlr.TerminalNode {
	return s.GetToken(LEQLParserTIME_UNIT, 0)
}

func (s *TimesliceClauseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TimesliceClauseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *TimesliceClauseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.EnterTimesliceClause(s)
	}
}

func (s *TimesliceClauseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(LEQLParserListener); ok {
		listenerT.ExitTimesliceClause(s)
	}
}

func (s *TimesliceClauseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case LEQLParserVisitor:
		return t.VisitTimesliceClause(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *LEQLParser) TimesliceClause() (localctx ITimesliceClauseContext) {
	localctx = NewTimesliceClauseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 74, LEQLParserRULE_timesliceClause)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(480)
		p.Match(LEQLParserTIMESLICE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(481)
		p.Match(LEQLParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(482)
		_la = p.GetTokenStream().LA(1)

		if !(_la == LEQLParserNUMBER || _la == LEQLParserTIME_UNIT) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}
	{
		p.SetState(483)
		p.Match(LEQLParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

func (p *LEQLParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	switch ruleIndex {
	case 6:
		var t *ExpressionContext = nil
		if localctx != nil {
			t = localctx.(*ExpressionContext)
		}
		return p.Expression_Sempred(t, predIndex)

	default:
		panic("No predicate with index: " + fmt.Sprint(ruleIndex))
	}
}

func (p *LEQLParser) Expression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 0:
		return p.Precpred(p.GetParserRuleContext(), 6)

	case 1:
		return p.Precpred(p.GetParserRuleContext(), 5)

	case 2:
		return p.Precpred(p.GetParserRuleContext(), 4)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}
