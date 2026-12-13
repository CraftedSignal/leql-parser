package leql

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

const keyCDNBody = `\[.*\]\|"\S*"\|".*"\|.*\|.*\|.*\|.*\|.*\|.*\|.*\|"(?P<organization>.*)`
const keyCDNQuery = `where( /\[.*\]\|"\S*"\|".*"\|.*\|.*\|.*\|.*\|.*\|.*\|.*\|"(?P<organization>.*)/) groupby(organization) calculate(COUNT)`

func keyCDNRead(t *testing.T, path string, out any) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, out); err != nil {
		t.Fatal(err)
	}
	return b
}
func TestKeyCDNSourceFaithfulness(t *testing.T) {
	var pack struct {
		Searches []struct {
			Name  string `json:"name"`
			Query string `json:"query"`
		} `json:"searches"`
	}
	b := keyCDNRead(t, "testdata/upstream/rapid7/key_cdn.json", &pack)
	if len(b) != 15411 || fmt.Sprintf("%x", sha256.Sum256(b)) != "366e17e0ac2fd5464cace003bf0beee7577019ae451fab190c1752593ee9640e" {
		t.Fatal("upstream source bytes changed")
	}
	if len(pack.Searches) <= 15 || pack.Searches[15].Name != "Organization" || pack.Searches[15].Query != keyCDNQuery {
		t.Fatal("upstream pointer or query changed")
	}
	var corpus []struct {
		Query string `json:"query"`
	}
	keyCDNRead(t, "testdata/scraped_queries.json", &corpus)
	if len(corpus) <= 151 || corpus[151].Query != pack.Searches[15].Query {
		t.Fatal("scraped query differs from pinned source")
	}
}
func TestKeyCDNPositiveStructure(t *testing.T) {
	var corpus []struct {
		Query string `json:"query"`
	}
	keyCDNRead(t, "testdata/scraped_queries.json", &corpus)
	q := corpus[151].Query
	check := func(conditions []Condition, groups, commands []string, computed map[string]string, errors []string, incomplete bool) {
		t.Helper()
		if len(errors) != 0 || incomplete || len(conditions) != 1 {
			t.Fatalf("diagnostics or missing condition: %v %v %+v", errors, incomplete, conditions)
		}
		c := conditions[0]
		if c.Field != "" || c.Operator != "regex" || c.Value != keyCDNBody || c.RegexFlags != "" || c.Negated {
			t.Fatalf("unexpected regex: %+v", c)
		}
		if !reflect.DeepEqual(groups, []string{"organization"}) || !reflect.DeepEqual(commands, []string{"where", "groupby", "calculate"}) || computed["calculate"] != "count()" {
			t.Fatalf("metadata: %v %v %v", groups, commands, computed)
		}
	}
	x := ExtractConditions(q)
	check(x.Conditions, x.GroupByFields, x.Commands, x.ComputedFields, x.Errors, x.ExpressionIncomplete)
	if x.Expression == nil || x.Expression.Operator != BooleanCondition || x.Expression.ConditionIndex != 0 || len(x.Expression.Children) != 0 {
		t.Fatalf("extraction expression: %+v", x.Expression)
	}
	s := AnalyzeQuery(q)
	check(s.Conditions, s.GroupByFields, s.Commands, s.ComputedFields, s.Errors, s.ExpressionIncomplete)
	if s.Expression == nil || s.Expression.Operator != BooleanCondition || s.Expression.Condition == nil || !reflect.DeepEqual(*s.Expression.Condition, s.Conditions[0]) || len(s.Expression.Children) != 0 {
		t.Fatalf("semantic expression: %+v", s.Expression)
	}
}
func TestKeyCDNMalformedControl(t *testing.T) {
	var old struct {
		Query string `json:"query"`
	}
	keyCDNRead(t, "testdata/invalid_keycdn_scrape.json", &old)
	if fmt.Sprintf("%x", sha256.Sum256([]byte(old.Query))) != "aa646c508c3e32a0524deb373ec1af16045e9bbd12b31142a0307f68d84d9141" {
		t.Fatal("negative input drift")
	}
	x := ExtractConditions(old.Query)
	if len(x.Errors) == 0 || !x.ExpressionIncomplete || x.Expression != nil {
		t.Fatalf("extraction accepted damaged query: %+v", x)
	}
	s := AnalyzeQuery(old.Query)
	if len(s.Errors) == 0 || !s.ExpressionIncomplete || s.Expression != nil {
		t.Fatalf("analysis accepted damaged query: %+v", s)
	}
}
