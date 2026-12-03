package leql

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// Missing structural SELECT checks used to report these queries as valid.
// Exercise every extraction and semantic entry point, including options/context.
func TestSelectStructuralValidationPublicAPIs(t *testing.T) {
	for _, tc := range []struct{ query, diagnostic string }{
		{`select(a.*) where(x=1)`, "wildcard"},
		{`select(a.*.b as alias) where(x=1)`, "wildcard"},
		{`select(a, b.*) where(x=1)`, "wildcard"},
		{`select(a) groupby(a)`, "groupby"},
		{`select(a) calculate(count)`, "calculate"},
		{`SELECT(a AS alias) where(x=1) GROUPBY(a) CALCULATE(count)`, "groupby"},
		{`from(logset) select(a) where(x=1)`, "first clause"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			for name, result := range clausePublicResults(tc.query) {
				data, err := json.Marshal(result)
				if err != nil {
					t.Fatal(err)
				}
				var got struct {
					Errors      []string
					Projections []Projection
				}
				if err := json.Unmarshal(data, &got); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(strings.Join(got.Errors, " "), tc.diagnostic) {
					t.Errorf("%s: missing %s diagnostic: %s", name, tc.diagnostic, data)
				}
				if len(got.Projections) != 0 {
					t.Errorf("%s: invalid projection metadata: %s", name, data)
				}
			}
		})
	}
}

func TestSelectRequiresWhereButPreservesProjectionPublicAPIs(t *testing.T) {
	for name, result := range clausePublicResults(`select(hostname as host) limit(5)`) {
		data, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Errors      []string
			Projections []Projection
			LimitValues []string `json:"limit_values"`
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(got.Errors, " "), "where") {
			t.Errorf("%s: missing SELECT scope diagnostic: %s", name, data)
		}
		if !reflect.DeepEqual(got.Projections, []Projection{{Field: "hostname", Source: "hostname", Alias: "host"}}) {
			t.Errorf("%s: best-effort projection was lost: %s", name, data)
		}
		if !reflect.DeepEqual(got.LimitValues, []string{"5"}) {
			t.Errorf("%s: independent limit metadata was lost: %s", name, data)
		}
	}

	for name, result := range clausePublicResults(`select(hostname) where(status=200)`) {
		data, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var got struct{ Errors []string }
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Errors) != 0 {
			t.Errorf("%s: SELECT with WHERE was rejected: %s", name, data)
		}
	}
}

func TestSelectLiteralSourceIdentity(t *testing.T) {
	query := `select("a.*" as quoted, 'raw*key' AS literal, a.field* as embedded, a.b as nested) where(x=1) sort(desc#key) limit(5)`
	want := []Projection{{Field: "a.*", Source: `"a.*"`, Alias: "quoted"}, {Field: "raw*key", Source: `'raw*key'`, Alias: "literal"}, {Field: "a.field*", Source: "a.field*", Alias: "embedded"}, {Field: "a.b", Source: "a.b", Alias: "nested"}}
	for name, result := range clausePublicResults(query) {
		data, _ := json.Marshal(result)
		var got struct {
			Errors      []string
			Projections []Projection
			Conditions  []Condition
			Sort        []SortSpecification
			LimitValues []string `json:"limit_values"`
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Errors) > 0 || !reflect.DeepEqual(got.Projections, want) || len(got.Conditions) != 1 || got.Conditions[0].Field != "x" || len(got.Sort) != 1 || !reflect.DeepEqual(got.LimitValues, []string{"5"}) {
			t.Errorf("%s: lost valid source or clauses: %s", name, data)
		}
	}
}

func TestSelectInvalidPermutationsRemainErrors(t *testing.T) {
	for _, query := range []string{
		`where(x=1) select(a)`, `groupby(a) select(a)`, `calculate(count) select(a)`,
		`select(a) select(b)`, `select(a) where(x=1) select(b)`,
		`select(*) where(x=1)`, `select(/a/) where(x=1)`, `select(a nope alias) where(x=1)`,
	} {
		for name, result := range clausePublicResults(query) {
			data, _ := json.Marshal(result)
			var got struct{ Errors []string }
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Errors) == 0 {
				t.Errorf("%s: accepted %s: %s", name, query, data)
			}
		}
	}
	r := ExtractConditions(`select(a.*) where(x=1) sort(desc#key) limit(5)`)
	if len(r.Errors) == 0 || len(r.Conditions) != 1 || r.Conditions[0].Field != "x" || len(r.Sort) != 1 || len(r.LimitValues) != 1 {
		t.Fatalf("invalid select damaged independent extraction: %+v", r)
	}
}
