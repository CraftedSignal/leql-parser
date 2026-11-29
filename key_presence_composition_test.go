package leql

import "testing"

// Rapid7 documents trailing-slash key presence and Boolean composition:
// https://docs.rapid7.com/insightidr/components-for-building-a-query/#key-expressions
func TestExplicitPresenceBooleanComposition(t *testing.T) {
	cases := []struct {
		query string
		want  func(bool, bool) bool
	}{
		{`where(obj.a/ AND obj.b/)`, func(a, b bool) bool { return a && b }},
		{`where(obj.a/ OR obj.b/)`, func(a, b bool) bool { return a || b }},
		{`where(NOT (obj.a/ OR obj.b/))`, func(a, b bool) bool { return !a && !b }},
		{`where((obj.a/) AND (obj.b/))`, func(a, b bool) bool { return a && b }},
		{`where(obj.a/ aNd obj.b/, loose)`, func(a, b bool) bool { return a && b }},
	}
	for _, tc := range cases {
		for api, parse := range exclusionParseAPIs() {
			r := parse(tc.query)
			if len(r.Errors) != 0 || len(r.Conditions) != 2 {
				t.Errorf("%s %s: %+v", api, tc.query, r)
				continue
			}
			for _, c := range r.Conditions {
				if (c.Field != "obj.a" && c.Field != "obj.b") || c.Operator != "exists" || c.RHS != nil {
					t.Errorf("%s %s wrong condition: %+v", api, tc.query, c)
				}
			}
			for mask := 0; mask < 4; mask++ {
				a, b := mask&1 != 0, mask&2 != 0
				if got := evalAllStringParse(t, r.Expression, r.Conditions, map[string]bool{"obj.a": a, "obj.b": b}); got != tc.want(a, b) {
					t.Errorf("%s %s truth %d", api, tc.query, mask)
				}
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			r := analyze(tc.query)
			if len(r.Errors) != 0 || len(r.Conditions) != 2 {
				t.Errorf("%s %s: %+v", api, tc.query, r)
				continue
			}
			for mask := 0; mask < 4; mask++ {
				a, b := mask&1 != 0, mask&2 != 0
				if got := evalAllStringSemantic(t, r.Expression, map[string]bool{"obj.a": a, "obj.b": b}); got != tc.want(a, b) {
					t.Errorf("%s %s truth %d", api, tc.query, mask)
				}
			}
		}
	}
}

func TestPresenceBeforeSlashOperandsAndRegexControls(t *testing.T) {
	for _, tc := range []struct {
		query               string
		fields, ops, values []string
	}{
		{`where(obj.a/ AND status="path/to/file")`, []string{"obj.a", "status"}, []string{"exists", "="}, []string{"", "path/to/file"}},
		{`where(obj.a/ AND dst=IP(10.0.0.0/8))`, []string{"obj.a", "dst"}, []string{"exists", "cidr"}, []string{"", "10.0.0.0/8"}},
		{`where(obj.a/ AND /failure/i)`, []string{"obj.a", ""}, []string{"exists", "regex"}, []string{"", "failure"}},
		{`where(obj.a/ AND msg=/failure/i)`, []string{"obj.a", "msg"}, []string{"exists", "=~"}, []string{"", "failure"}},
		{`where((obj.a/) AND /failure/i)`, []string{"obj.a", ""}, []string{"exists", "regex"}, []string{"", "failure"}},
		{`where("obj.a" AND / AND obj.b/)`, []string{"", ""}, []string{"keyword", "regex"}, []string{"obj.a", " AND obj.b"}},
		{`where(obj.a =~ / AND obj.b/)`, []string{"obj.a"}, []string{"=~"}, []string{" AND obj.b"}},
	} {
		for api, parse := range exclusionParseAPIs() {
			r := parse(tc.query)
			if len(r.Errors) != 0 || len(r.Conditions) != len(tc.ops) {
				t.Errorf("%s %s: %+v", api, tc.query, r)
				continue
			}
			for i, c := range r.Conditions {
				if c.Field != tc.fields[i] || c.Operator != tc.ops[i] || c.Value != tc.values[i] {
					t.Errorf("%s %s condition %d: %+v", api, tc.query, i, c)
				}
			}
		}
		for api, analyze := range exclusionSemanticAPIs() {
			r := analyze(tc.query)
			if len(r.Errors) != 0 || len(r.Conditions) != len(tc.ops) {
				t.Errorf("%s %s: %+v", api, tc.query, r)
				continue
			}
			for i, c := range r.Conditions {
				if c.Field != tc.fields[i] || c.Operator != tc.ops[i] || c.Value != tc.values[i] {
					t.Errorf("%s %s condition %d: %+v", api, tc.query, i, c)
				}
			}
		}
	}
}
