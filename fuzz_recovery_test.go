package leql

import (
	"context"
	"strings"
	"testing"
)

func fuzzResultHasRecoveredParserPanic(result *ParseResult) bool {
	if result == nil {
		return false
	}
	for _, diagnostic := range result.Errors {
		// Match only the reserved diagnostic item prefix, never echoed input.
		if strings.HasPrefix(diagnostic, "parser panic: ") {
			return true
		}
	}
	return false
}

// A recovered internal panic must fail mutation even though public parsing
// deliberately returns a nonnil result instead of propagating the panic.
func TestFuzzDetectorRejectsRecoveredParserPanic(t *testing.T) {
	recovered := ExtractConditionsContext(panicDeadlineContext{context.Background()}, `where(x=1)`)
	if recovered == nil || len(recovered.Errors) == 0 {
		t.Fatalf("public recovery did not produce diagnostic: %+v", recovered)
	}
	if !fuzzResultHasRecoveredParserPanic(recovered) {
		t.Fatalf("fuzz detector accepted public panic recovery: %+v", recovered)
	}
}

func TestFuzzDetectorAllowsExpectedFailures(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	limits := defaultParseLimits()
	limits.maxWork = 1
	for name, result := range map[string]*ParseResult{
		"valid":         ExtractConditions(`where(x=1)`),
		"malformed":     ExtractConditions(`where(`),
		"canceled":      ExtractConditionsContext(ctx, `where(x=1)`),
		"limited":       extractConditionsContext(context.Background(), `where(x=1)`, limits),
		"echoed_marker": {Errors: []string{`line 1: unexpected input 'parser panic: echoed query'`}},
	} {
		t.Run(name, func(t *testing.T) {
			if result == nil || (name != "valid" && len(result.Errors) == 0) {
				t.Fatalf("expected control result/diagnostic: %+v", result)
			}
			if fuzzResultHasRecoveredParserPanic(result) {
				t.Fatalf("fuzz detector rejected ordinary result: %+v", result)
			}
		})
	}
}
