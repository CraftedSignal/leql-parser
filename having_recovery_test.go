package leql

import (
	"encoding/json"
	"strings"
	"testing"
)

// A recovered token stream must not turn a damaged aggregate filter into
// apparently authored metadata. Preserve independent event and sorting clauses.
func TestHavingLexicalDamageDoesNotInventPredicate(t *testing.T) {
	for _, query := range []string{
		`where(status=200) groupby(user) having(count>1@ ) sort(desc)`,
		`where(status=200) groupby(user) calculate(sum:duration) having(sum:duration@ >1) sort(desc)`,
		`where(status=200) groupby(user) having(count@ >1) sort(desc)`,
		`where(status=200) groupby(user) calculate(sum:"中😀") having(sum:"中😀" >1@ ) sort(desc)`,
		`where(status=200) groupby(user) having(count>1 sort(desc)`,
	} {
		for name, result := range clausePublicResults(query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Errors     []string
				Having     *HavingPredicate
				Conditions []Condition
				Sort       []SortSpecification
				Commands   []string
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Errors) == 0 || got.Having != nil {
				t.Errorf("%s %s: damaged predicate published: %s", name, query, data)
			}
			if len(got.Conditions) != 1 || got.Conditions[0].Field != "status" || len(got.Sort) != 1 || !strings.Contains(strings.Join(got.Commands, " "), "having") {
				t.Errorf("%s: independent metadata lost: %s", name, data)
			}
		}
	}
}

func TestHavingRecoveryIsClauseLocal(t *testing.T) {
	for _, query := range []string{
		`where(status@ =200) groupby(user) having(count>1) sort(desc)`,
		`where(status=200) groupby(user) having(count>1) sort(desc@ )`,
		`where(status=200) groupby(user) calculate(sum:"中😀@") having(sum:"中😀@" >1) sort(desc)`,
		`where(status=200) groupby(user) having(count="@") sort(desc)`,
	} {
		for name, result := range clausePublicResults(query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got struct{ Having *HavingPredicate }
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.Having == nil {
				t.Errorf("%s %s: intact predicate lost: %s", name, query, data)
			}
		}
	}
}
