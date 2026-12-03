package leql

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
)

func clausePublicResults(query string) map[string]any {
	ctx := context.Background()
	return map[string]any{
		"extract": ExtractConditions(query), "extract-context": ExtractConditionsContext(ctx, query),
		"extract-options": ExtractConditionsWithOptions(query, Options{}), "extract-context-options": ExtractConditionsContextWithOptions(ctx, query, Options{}),
		"analyze": AnalyzeQuery(query), "analyze-context": AnalyzeQueryContext(ctx, query),
		"analyze-options": AnalyzeQueryWithOptions(query, Options{}), "analyze-context-options": AnalyzeQueryContextWithOptions(ctx, query, Options{}),
	}
}

// Rapid7 documents projection order/aliases and authored multidimensional limits:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/
// Ordered sort directions and #key: https://docs.rapid7.com/insightidr/search-your-logs/
func TestClauseMetadataPublicAPIs(t *testing.T) {
	for _, tc := range []struct{ query, want string }{
		{`select(hostname as host, "process.name" AS process, 'raw key') where(result=FAILED) limit(+05, 1.00e2)`, `{"projections":[{"field":"hostname","source":"hostname","alias":"host"},{"field":"process.name","source":"\"process.name\"","alias":"process"},{"field":"raw key","source":"'raw key'"}],"limit_values":["+05","1.00e2"]}`},
		{`groupby(user,service) calculate(count) sort(ASCENDING, desc#key, ascending custom) limit(100,20)`, `{"sort":[{"direction":"ASCENDING"},{"direction":"desc","target":"#key"},{"direction":"ascending","target":"custom"}],"limit_values":["100","20"]}`},
		{`where(result=FAILED)`, `{}`},
		{`limit(-1,0,999999999999999999999,1e999999)`, `{"limit_values":["-1","0","999999999999999999999","1e999999"]}`},
	} {
		for name, result := range clausePublicResults(tc.query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]json.RawMessage
			if err = json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if err = json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			if _, ok := got["errors"]; ok {
				t.Fatalf("%s %s: %s", name, tc.query, data)
			}
			for _, key := range []string{"projections", "sort", "limit_values"} {
				var gv, wv any
				if got[key] != nil {
					if err = json.Unmarshal(got[key], &gv); err != nil {
						t.Fatal(err)
					}
				}
				if want[key] != nil {
					if err = json.Unmarshal(want[key], &wv); err != nil {
						t.Fatal(err)
					}
				}
				if !reflect.DeepEqual(gv, wv) {
					t.Errorf("%s %s: %s got %s want %s", name, tc.query, key, got[key], want[key])
				}
			}
		}
	}
}

func TestClauseMetadataDistinguishesQueries(t *testing.T) {
	for _, pair := range [][2]string{
		{`select(hostname as host, process.name as process) where(result=FAILED) limit(5)`, `select(hostname as machine, process.name as proc) where(result=FAILED) limit(10)`},
		{`groupby(user,service) calculate(count) sort(desc) limit(100,20)`, `groupby(user,service) calculate(count) sort(asc) limit(5,2)`},
		{`groupby(user) calculate(count) sort(asc#key)`, `groupby(user) calculate(count) sort(asc key)`},
	} {
		for name, a := range clausePublicResults(pair[0]) {
			b := clausePublicResults(pair[1])[name]
			aj, _ := json.Marshal(a)
			bj, _ := json.Marshal(b)
			if string(aj) == string(bj) {
				t.Errorf("%s collapses %q and %q: %s", name, pair[0], pair[1], aj)
			}
		}
	}
}

func TestClauseMetadataRecovery(t *testing.T) {
	for _, tc := range []struct{ query, key string }{
		{`select(hostname as) where(result=FAILED)`, "projections"},
		{`select(hostname nope host) where(result=FAILED)`, "projections"},
		{`select(hostname as host, ) where(result=FAILED)`, "projections"},
		{`select(hostname`, "projections"},
		{`sort(asc,)`, "sort"}, {`sort(desc#)`, "sort"}, {`sort()`, "sort"}, {`sort(asc`, "sort"},
		{`limit(5,)`, "limit_values"}, {`limit()`, "limit_values"}, {`limit(5 garbage)`, "limit_values"}, {`limit(5`, "limit_values"},
	} {
		for name, result := range clausePublicResults(tc.query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]json.RawMessage
			if err = json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got["errors"] == nil || got[tc.key] != nil {
				t.Errorf("%s %s fabricated %s: %s", name, tc.query, tc.key, data)
			}
		}
	}
	// Local recovery must not discard independently authored later clauses.
	r := ExtractConditions(`select(hostname nope host) where(result=FAILED) sort(desc#key) limit(5)`)
	if len(r.Projections) != 0 || len(r.Sort) != 1 || len(r.LimitValues) != 1 || len(r.Conditions) != 1 {
		t.Fatalf("clause recovery crossed boundaries: %+v", r)
	}
}

func TestClauseMetadataCloneAndJSON(t *testing.T) {
	r := ExtractConditions(`select("raw key" as alias) where(result=FAILED) sort(desc#key) limit(+05,1.0e2)`)
	s := semanticFromExtraction(r, nil)
	if len(r.Errors) > 0 || !reflect.DeepEqual(r.Projections, s.Projections) || !reflect.DeepEqual(r.Sort, s.Sort) || !reflect.DeepEqual(r.LimitValues, s.LimitValues) {
		t.Fatalf("metadata lost: %+v %+v", r, s)
	}
	if !reflect.DeepEqual(r.Commands, []string{"select", "where", "sort", "limit"}) || len(r.Conditions) != 1 || r.Conditions[0].Field != "result" {
		t.Fatalf("legacy output changed: %+v", r)
	}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var copy SemanticQuery
	if err = json.Unmarshal(data, &copy); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, &copy) {
		t.Fatalf("JSON roundtrip lost metadata: %s", data)
	}
	s.Projections[0].Alias = "changed"
	s.Sort[0].Target = "changed"
	s.LimitValues[0] = "changed"
	if r.Projections[0].Alias != "alias" || r.Sort[0].Target != "#key" || r.LimitValues[0] != "+05" {
		t.Fatal("semantic slices alias extraction")
	}
}

func TestClauseMetadataCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	query := `select(hostname as host) where(result=FAILED) sort(desc#key) limit(5)`
	for _, r := range []*ParseResult{ExtractConditionsContext(ctx, query), ExtractConditionsContextWithOptions(ctx, query, Options{})} {
		if len(r.Errors) == 0 || len(r.Projections)+len(r.Sort)+len(r.LimitValues) != 0 {
			t.Fatalf("canceled extraction published partial metadata: %+v", r)
		}
	}
	for _, r := range []*SemanticQuery{AnalyzeQueryContext(ctx, query), AnalyzeQueryContextWithOptions(ctx, query, Options{})} {
		if len(r.Errors) == 0 || len(r.Projections)+len(r.Sort)+len(r.LimitValues) != 0 {
			t.Fatalf("canceled analysis published partial metadata: %+v", r)
		}
	}
}

func TestClauseMetadataBudget(t *testing.T) {
	for _, query := range []string{`select(a,b,c) where(x=1)`, `sort(asc,desc,asc#key)`, `limit(1,2,3)`} {
		limits := defaultParseLimits()
		limits.maxOutputItems = 2
		r := extractConditionsContext(context.Background(), query, limits)
		if len(r.Errors) == 0 || len(r.Projections)+len(r.Sort)+len(r.LimitValues) != 0 {
			t.Fatalf("output bound did not reject atomically: %s %+v", query, r)
		}
	}
	for name, convert := range map[string]func(*parseBudget){
		"projections": func(b *parseBudget) { cloneProjections([]Projection{{Field: "a"}, {Field: "b"}}, b) },
		"sort": func(b *parseBudget) {
			cloneSortSpecifications([]SortSpecification{{Direction: "asc"}, {Direction: "desc"}}, b)
		},
		"limits": func(b *parseBudget) { cloneSemanticStrings([]string{"1", "2"}, b) },
	} {
		t.Run(name, func(t *testing.T) {
			limits := defaultParseLimits()
			limits.maxOutputItems = 1
			budget, cancel := newParseBudget(context.Background(), limits)
			defer cancel()
			defer func() {
				value := recover()
				if _, ok := value.(budgetAbort); !ok {
					t.Fatalf("clone not bounded: %v", value)
				}
			}()
			convert(budget)
		})
	}
}

func TestClauseMetadataSemanticBudget(t *testing.T) {
	for _, query := range []string{`select(a) where(x=1)`, `sort(asc,desc,asc#key)`, `limit(1,2,3)`} {
		limits := defaultParseLimits()
		limits.maxOutputItems = 5
		extracted := extractConditionsContext(context.Background(), query, limits)
		if len(extracted.Errors) != 0 {
			t.Fatalf("unexpected extraction failure: %s %+v", query, extracted)
		}
		analyzed := analyzeQueryContext(context.Background(), query, limits)
		if len(analyzed.Errors) == 0 || len(analyzed.Projections)+len(analyzed.Sort)+len(analyzed.LimitValues) != 0 {
			t.Fatalf("semantic conversion did not share output budget: %s %+v", query, analyzed)
		}
	}
}

func TestClauseMetadataLexicalRecovery(t *testing.T) {
	for _, tc := range []struct{ query, missing string }{
		{`select("中😀" as host@ ) where(result=FAILED) sort(desc#key) limit(5)`, "projections"},
		{`select(hostname@ as host) where(result=FAILED) sort(desc#key) limit(5)`, "projections"},
		{`select(hostname as host@ ) where(result=FAILED) sort(desc#key) limit(5)`, "projections"},
		{`select(hostname) where(result=FAILED) sort(asc@ #key) limit(5)`, "sort"},
		{`select(hostname) where(result=FAILED) sort(desc#key) limit(5@ ,20)`, "limit_values"},
		{`select(hostname) where(result=FAILED) sort(desc#key) limit(@ 5)`, "limit_values"},
	} {
		for name, result := range clausePublicResults(tc.query) {
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]json.RawMessage
			if err = json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if string(got["errors"]) != `["token recognition error at: '@ '"]` {
				t.Errorf("%s: original lexer diagnostic changed: %s", name, data)
			}
			if got["errors"] == nil || got[tc.missing] != nil {
				t.Errorf("%s: damaged clause published: %s", name, data)
			}
			for _, key := range []string{"conditions", "projections", "sort", "limit_values"} {
				if key != tc.missing && got[key] == nil {
					t.Errorf("%s: valid %s lost: %s", name, key, data)
				}
			}
		}
	}
	for _, query := range []string{`select("host@ name" as host) where(result=FAILED) sort(desc#key) limit(5)`, "select( hostname as host )\nwhere(result=FAILED) sort( desc #key ) limit( 5 , 20 )"} {
		for name, result := range clausePublicResults(query) {
			data, _ := json.Marshal(result)
			var got map[string]json.RawMessage
			_ = json.Unmarshal(data, &got)
			if got["errors"] != nil || got["projections"] == nil || got["sort"] == nil || got["limit_values"] == nil {
				t.Errorf("%s: valid authored content rejected: %s", name, data)
			}
		}
	}
}

func TestClauseMetadataLexicalErrorBudget(t *testing.T) {
	query := "select(hostname" + strings.Repeat("@ ", 33) + ") where(result=FAILED) sort(desc#key) limit(5)"
	for name, result := range clausePublicResults(query) {
		data, _ := json.Marshal(result)
		var got map[string]json.RawMessage
		_ = json.Unmarshal(data, &got)
		if !strings.Contains(string(got["errors"]), "syntax error count") {
			t.Errorf("%s: missing resource error: %s", name, data)
		}
		for _, key := range []string{"projections", "sort", "limit_values"} {
			if got[key] != nil {
				t.Errorf("%s: error overflow published %s: %s", name, key, data)
			}
		}
	}
	limits := defaultParseLimits()
	limits.maxWork = 1
	r := extractConditionsContext(context.Background(), `select(a@ as b) sort(asc) limit(5)`, limits)
	if len(r.Errors) == 0 || len(r.Projections)+len(r.Sort)+len(r.LimitValues) != 0 {
		t.Fatalf("work bound published metadata: %+v", r)
	}
}

func TestClauseMetadataLexicalSpanBudget(t *testing.T) {
	limits := defaultParseLimits()
	limits.maxWork = 1
	budget, cancel := newParseBudget(context.Background(), limits)
	defer cancel()
	e := &conditionExtractor{budget: budget, lexicalDamage: []sourceSpan{{start: 100, end: 101}, {start: 102, end: 103}}}
	lexer := NewLEQLLexer(antlr.NewInputStream("limit(5)"))
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	ctx := NewLEQLParser(stream).LimitClause()
	defer func() {
		if _, ok := recover().(budgetAbort); !ok {
			t.Fatal("lexical overlap scan did not charge work")
		}
	}()
	e.hasLexicalDamage(ctx)
}

func TestClauseMetadataLexicalDamageOutsideClauses(t *testing.T) {
	for name, result := range clausePublicResults(`select("中😀@" as host) where(result@ =FAILED) sort(desc#key) limit(5)`) {
		data, _ := json.Marshal(result)
		var got map[string]json.RawMessage
		_ = json.Unmarshal(data, &got)
		if got["errors"] == nil {
			t.Errorf("%s: diagnostic lost: %s", name, data)
		}
		for _, key := range []string{"projections", "sort", "limit_values"} {
			if got[key] == nil {
				t.Errorf("%s: unrelated %s suppressed: %s", name, key, data)
			}
		}
	}
}
