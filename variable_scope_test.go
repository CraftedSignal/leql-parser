package leql

import (
	"encoding/json"
	"strings"
	"testing"
)

// Rapid7 limits variable references to WHERE; a quoted placeholder is text.
// https://docs.rapid7.com/insightidr/use-variables-in-queries/#limitations
func TestVariableReferencesRestrictedToWhere(t *testing.T) {
	for _, tc := range []struct {
		query   string
		invalid bool
	}{
		{`from(source=${log_name}) where(status=200)`, true},
		{`from(${log_name}) where(status=200)`, true},
		{`from(where(${log_name})) where(status=200)`, true},
		{`where(status=200) groupby(user) having(count>${limit})`, true},
		{`where(geoip_organization=${vpn})`, false},
		{`where(geoip_country_code NOT IN [${countries}])`, false},
		{`where(${phrase})`, false},
		{`from(source="${log_name}") where(status=200)`, false},
	} {
		for name, result := range clausePublicResults(tc.query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Errors []string `json:"errors"`
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			found := strings.Contains(strings.Join(wire.Errors, " "), "variable reference is only supported in where")
			if found != tc.invalid || (!tc.invalid && len(wire.Errors) != 0) {
				t.Errorf("%s %q errors=%v; invalid=%t", name, tc.query, wire.Errors, tc.invalid)
			}
		}
	}
}

func TestOutOfScopeVariableRetainsBestEffortData(t *testing.T) {
	query := `from(source=${log_name}) where(status=200) groupby(user) having(count>${limit})`
	parsed := ExtractConditions(query)
	semantic := AnalyzeQuery(query)
	for name, errors := range map[string][]string{"extract": parsed.Errors, "analyze": semantic.Errors} {
		if len(errors) != 2 || !strings.Contains(errors[0], `${log_name}`) || !strings.Contains(errors[1], `${limit}`) {
			t.Errorf("%s diagnostics=%v", name, errors)
		}
	}
	if parsed.From == nil || parsed.Expression == nil || parsed.ExpressionIncomplete || len(parsed.Conditions) != 2 || parsed.Conditions[0].RHS == nil || parsed.Conditions[0].RHS.Kind != OperandVariable || semantic.From == nil || semantic.Expression == nil || semantic.ExpressionIncomplete {
		t.Fatalf("semantic diagnostic damaged best-effort data: parsed=%+v semantic=%+v", parsed, semantic)
	}
}
