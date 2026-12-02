package leql

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// The source corpus contains snippets, placeholders and apparent documentation
// typos as well as complete queries. Keep these exclusions explicit: the rest
// of the vendor examples must parse exactly as authored, without relying on the
// modified copies in corpus.json. Exclusions record uncertainty, not a claim
// that Rapid7 rejects those strings.
func TestRapid7DocumentationQueriesAsAuthored(t *testing.T) {
	data, err := os.ReadFile("testdata/rapid7_docs_corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries []corpusEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}
	excluded := map[string]string{
		`dessert="banana pudding"`:                                                                   "search pattern rather than a complete where query",
		`where(result ISTARTS-WITH "failed") groupby(user)sort(dsc)`:                                 "one example uses dsc; the documented direction list uses desc",
		`where(asset_os_family=windows AND file_name=<file name>) groupby(user)`:                     "placeholder, not an executable value",
		`where(asset_os_family=windows AND file_name=<file name>) calculate(COUNT) timeslice(1440m)`: "placeholder, not an executable value",
		`where(asset_os_family=windows AND asset=<asset name>) groupby(process)`:                     "placeholder, not an executable value",
		`where(process.cmd_line icontains-all ["\downloads\","setup.exe"])groupby(process.cmd_line)`: "unescaped closing quote in example",
		`remoteIP = /"197\.149\.[12][0-59][0-9]\.[0-2].*\/NX"/`:                                      "search pattern rather than a complete where query",
	}
	whereClause := regexp.MustCompile(`(?i)\bwhere\s*\(`)
	seen := make(map[string]bool, len(excluded))
	tested := 0
	for _, entry := range entries {
		if _, skip := excluded[entry.Query]; skip {
			seen[entry.Query] = true
			continue
		}
		tested++
		result := ExtractConditions(entry.Query)
		if len(result.Errors) != 0 {
			t.Errorf("%q: unexpected errors: %v", entry.Query, result.Errors)
		}
		if result.ExpressionIncomplete {
			t.Errorf("%q: incomplete filter", entry.Query)
		}
		if whereClause.MatchString(entry.Query) && (len(result.Conditions) == 0 || result.Expression == nil) {
			t.Errorf("%q: authored WHERE filter was not retained", entry.Query)
		}
		if len(result.Conditions) > 0 && result.Expression == nil {
			t.Errorf("%q: conditions have no Boolean expression", entry.Query)
		}
		if len(result.Conditions) == 0 && len(result.GroupByFields) == 0 && len(result.Commands) == 0 {
			t.Errorf("%q: no conditions or clauses", entry.Query)
		}
	}
	if tested < 250 {
		t.Errorf("tested %d vendor queries; corpus unexpectedly small", tested)
	}
	for query, reason := range excluded {
		if !seen[query] {
			t.Errorf("stale exclusion %q (%s)", query, reason)
		}
	}
}
