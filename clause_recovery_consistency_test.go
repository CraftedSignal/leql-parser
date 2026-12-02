package leql

import (
	"encoding/json"
	"strings"
	"testing"
)

// Invalid characters can be discarded by the lexer without appearing as parse
// tree recovery nodes. Clause metadata must not describe a reconstructed query.
func TestAggregationClauseLexicalRecovery(t *testing.T) {
	for _, tc := range []struct {
		query, key, command string
		survivors           map[string]string
	}{
		{`where(status=200) groupby(user@ ) calculate(count) sort(desc)`, "group_by_fields", "groupby", map[string]string{"computed_fields": `{"calculate":"count()"}`, "sort": `[{"direction":"desc"}]`}},
		{`where(status=200) groupby(user) calculate(sum:duration@ ) sort(desc)`, "computed_fields", "calculate", map[string]string{"group_by_fields": `["user"]`, "sort": `[{"direction":"desc"}]`}},
		{`where(status=200) calculate(count) timeslice(30m@ )`, "timeslice", "timeslice", map[string]string{"computed_fields": `{"calculate":"count()"}`}},
		{`where(status=200) groupby(user calculate(count) sort(desc)`, "group_by_fields", "groupby", map[string]string{"computed_fields": `{"calculate":"count()"}`, "sort": `[{"direction":"desc"}]`}},
		{`where(status=200) groupby(user) calculate(sum:duration sort(desc)`, "computed_fields", "calculate", map[string]string{"group_by_fields": `["user"]`, "sort": `[{"direction":"desc"}]`}},
		{`where(status=200) calculate(count) timeslice(30m`, "timeslice", "timeslice", map[string]string{"computed_fields": `{"calculate":"count()"}`}},
	} {
		for name, result := range clausePublicResults(tc.query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got["errors"] == nil || got[tc.key] != nil {
				t.Errorf("%s %s: invented %s: %s", name, tc.query, tc.key, data)
			}
			if !strings.Contains(string(got["commands"]), tc.command) || !strings.Contains(string(got["conditions"]), `"field":"status"`) {
				t.Errorf("%s %s: lost independent data: %s", name, tc.query, data)
			}
			for key, want := range tc.survivors {
				if string(got[key]) != want {
					t.Errorf("%s %s: %s = %s, want %s", name, tc.query, key, got[key], want)
				}
			}
		}
	}
}

func TestAggregationClauseIntactQuotedAndLocalDamage(t *testing.T) {
	for _, query := range []string{
		`where(status="中😀@") groupby("user@") calculate(sum:"v@") timeslice(30m)`,
		`where(status@ =200) groupby("user@") calculate(sum:"v@") timeslice(30m)`,
	} {
		for name, result := range clausePublicResults(query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			for key, want := range map[string]string{"group_by_fields": `["user@"]`, "computed_fields": `{"calculate":"sum(v@)"}`, "timeslice": `{"kind":"duration","value":"30m"}`} {
				if string(got[key]) != want {
					t.Errorf("%s %s: %s = %s, want %s", name, query, key, got[key], want)
				}
			}
		}
	}
}
