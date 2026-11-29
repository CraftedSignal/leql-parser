package leql

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

// Rapid7 documents counts from 1 to 200 inclusive and duration units:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
func TestTimesliceMetadataAndCountBounds(t *testing.T) {
	for _, tc := range []struct {
		argument, kind string
		bad            bool
	}{
		{"1", "count", false}, {"200", "count", false}, {"1.0", "count", false},
		{"199.999", "count", true}, {"1.5", "count", true}, {"2e2", "count", false}, {"+1", "count", false},
		{"1.0000", "count", false}, {"150e-1", "count", false}, {"0.01e2", "count", false}, {"1.5e1", "count", false}, {"2000e-1", "count", false},
		{"15e-1", "count", true}, {"1.01", "count", true}, {"100000000000000000001e-20", "count", true},
		{"0", "count", true}, {"-1", "count", true}, {"201", "count", true},
		{"0.999999999999999999999", "count", true}, {"200.000000000000000001", "count", true},
		{"1e99999999999999999", "count", true}, {"1e-99999999999999999", "count", true},
		{"30m", "duration", false}, {"1h", "duration", false}, {"999d", "duration", false},
	} {
		query := `where(status=200) calculate(count) timeslice(` + tc.argument + `)`
		ctx := context.Background()
		for name, result := range map[string]any{
			"extract": ExtractConditions(query), "extract-context": ExtractConditionsContext(ctx, query),
			"extract-options": ExtractConditionsWithOptions(query, Options{}), "extract-context-options": ExtractConditionsContextWithOptions(ctx, query, Options{}),
			"semantic": AnalyzeQuery(query), "semantic-context": AnalyzeQueryContext(ctx, query),
			"semantic-options": AnalyzeQueryWithOptions(query, Options{}), "semantic-context-options": AnalyzeQueryContextWithOptions(ctx, query, Options{}),
		} {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Errors     []string `json:"errors"`
				Conditions []struct {
					Field string `json:"field"`
				} `json:"conditions"`
				Timeslice *struct{ Kind, Value string } `json:"timeslice"`
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			if wire.Timeslice == nil || wire.Timeslice.Kind != tc.kind || wire.Timeslice.Value != tc.argument || len(wire.Conditions) != 1 || wire.Conditions[0].Field != "status" {
				t.Errorf("%s %s lost metadata: %s", name, tc.argument, data)
			}
			message := strings.Join(wire.Errors, " ")
			if tc.bad != strings.Contains(message, "timeslice count must be a whole number between 1 and 200") || (!tc.bad && message != "") {
				t.Errorf("%s %s: %v", name, tc.argument, wire.Errors)
			}
		}
	}
}

func TestTimesliceRecoveryAndClone(t *testing.T) {
	if ExtractConditions(`where(x=1)`).Timeslice != nil || AnalyzeQuery(`where(x=1)`).Timeslice != nil {
		t.Fatal("query without timeslice acquired one")
	}
	for _, query := range []string{`where(x=1) timeslice()`, `where(x=1) timeslice(garbage)`, `where(x=1) timeslice(1 2)`} {
		for _, result := range []*ParseResult{ExtractConditions(query), ExtractConditionsContext(context.Background(), query)} {
			if len(result.Errors) == 0 || result.Timeslice != nil {
				t.Errorf("%s: fabricated time slice: %+v", query, result)
			}
		}
	}
	result := ExtractConditions(`where(x=1) timeslice(30m)`)
	semantic := semanticFromExtraction(result, nil)
	if result.Timeslice == nil || semantic.Timeslice == nil {
		t.Fatal("missing time slice")
	}
	semantic.Timeslice.Value = "changed"
	if result.Timeslice.Value != "30m" {
		t.Fatal("semantic projection aliases extraction")
	}
}

func TestTimesliceRangeCheckUsesWorkBudget(t *testing.T) {
	limits := defaultParseLimits()
	limits.maxWork = 2
	budget, cancel := newParseBudget(context.Background(), limits)
	defer cancel()
	defer func() {
		value := recover()
		abort, ok := value.(budgetAbort)
		if !ok || !strings.Contains(abort.err.Error(), "work budget") {
			t.Fatalf("expected bounded scan to stop: %v", value)
		}
	}()
	validTimesliceCount(strings.Repeat("0", 1024)+"1", budget)
}

// A bounded, independent rational oracle catches decimal rounding and exponent
// edge cases without letting fuzz inputs allocate unbounded integer powers.
func FuzzTimesliceBounds(f *testing.F) {
	for _, tc := range []struct {
		whole    int64
		fraction uint16
		exp      int8
	}{
		{0, 9999, 0}, {1, 0, 0}, {2, 0, 2}, {200, 1, 0}, {-1, 0, 0},
	} {
		f.Add(tc.whole, tc.fraction, tc.exp)
	}
	f.Fuzz(func(t *testing.T, whole int64, fraction uint16, exponent int8) {
		exponent %= 16
		text := fmt.Sprintf("%d.%04de%d", whole, fraction%10000, exponent)
		n, ok := new(big.Rat).SetString(text)
		if !ok {
			t.Fatalf("invalid generated rational %q", text)
		}
		want := n.IsInt() && n.Cmp(big.NewRat(1, 1)) >= 0 && n.Cmp(big.NewRat(200, 1)) <= 0
		if got := validTimesliceCount(text, nil); got != want {
			t.Fatalf("%q: got %t, want %t", text, got, want)
		}
	})
}

func TestTimesliceInputCapAndLongWholeForms(t *testing.T) {
	// A legal mantissa can shift by at most the public 128KiB input cap, well
	// below the saturated exponent magnitude. No decimal powers are allocated.
	digits := 10000
	argument := "1" + strings.Repeat("0", digits) + "e-" + fmt.Sprint(digits)
	result := ExtractConditions("where(x=1) timeslice(" + argument + ")")
	if len(result.Errors) > 0 || result.Timeslice == nil || result.Timeslice.Value != argument {
		t.Fatalf("long exact whole value lost: errors=%v", result.Errors)
	}
	oversized := "timeslice(" + strings.Repeat("0", defaultParseLimits().maxInputBytes) + "1)"
	result = ExtractConditions(oversized)
	if len(result.Errors) == 0 || !strings.Contains(strings.Join(result.Errors, " "), "input bytes") || result.Timeslice != nil {
		t.Fatal("input cap did not reject atomically")
	}
	for _, query := range []string{"where(x=1) timeslice(1e)", "where(x=1) timeslice(1,)", "where(x=1) timeslice(1 garbage)"} {
		result = ExtractConditions(query)
		if len(result.Errors) == 0 || result.Timeslice != nil {
			t.Fatalf("recovery fabricated metadata: %s %+v", query, result)
		}
	}
}
