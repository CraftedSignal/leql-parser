package leql

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDeduplicateConditionsPreservesDelimitedLegacyPredicates(t *testing.T) {
	for _, conditions := range [][]Condition{
		{{Field: "a|=|b", Operator: "=", Value: "c"}, {Field: "a", Operator: "=", Value: "b|=|c"}},
		{{Field: "a", Operator: "in", Value: "x", Alternatives: []string{"a\x00b", "c"}}, {Field: "a", Operator: "in", Value: "x", Alternatives: []string{"a", "b\x00c"}}},
	} {
		// Legacy JSON results have no typed RHS; punctuation is authored data.
		wire, err := json.Marshal(conditions)
		if err != nil {
			t.Fatal(err)
		}
		var decoded []Condition
		if err = json.Unmarshal(wire, &decoded); err != nil {
			t.Fatal(err)
		}
		input := append(append([]Condition{}, decoded...), decoded...)
		if got := DeduplicateConditions(input); !reflect.DeepEqual(got, decoded) {
			t.Fatalf("distinct predicate identity lost: got %+v want %+v", got, decoded)
		}
	}
}

func TestDeduplicateConditionsIdentityCompatibility(t *testing.T) {
	base := Condition{Field: "Field", Operator: "=", Value: "x", SourceField: "Original"}
	equivalent := base
	equivalent.Field = "field"
	equivalent.SourceField = "original"
	equivalent.PipeStage = 2
	equivalent.LogicalOp = "OR"
	equivalent.Alternatives = []string{}
	if got := DeduplicateConditions([]Condition{base, equivalent}); len(got) != 1 || !reflect.DeepEqual(got[0], base) {
		t.Fatalf("predicate identity changed: %+v", got)
	}
	variants := []Condition{base}
	for _, change := range []func(*Condition){
		func(c *Condition) { c.Loose = true }, func(c *Condition) { c.Negated = true }, func(c *Condition) { c.CaseInsensitive = true },
		func(c *Condition) { c.RegexFlags = "i" }, func(c *Condition) { c.IsComputed = true }, func(c *Condition) { c.SourceField = "other" },
		func(c *Condition) { c.RHS = &Operand{Kind: OperandString, Value: "x"} }, func(c *Condition) { c.Alternatives = []string{"x"} },
	} {
		variant := base
		change(&variant)
		variants = append(variants, variant)
	}
	if got := DeduplicateConditions(variants); len(got) != len(variants) {
		t.Fatalf("distinct matching metadata lost: %+v", got)
	}
	cyclic := base
	cyclic.RHS = &Operand{Kind: OperandList, Items: make([]Operand, 1)}
	cyclic.RHS.Items[0] = *cyclic.RHS
	if got := DeduplicateConditions([]Condition{cyclic, cyclic}); len(got) != 2 {
		t.Fatal("unencodable predicates were collapsed")
	}
}

func TestDeduplicateParsedAndLegacyDelimitedPredicates(t *testing.T) {
	for api, result := range clausePublicResults(`where("a|=|b"="c" OR a="b|=|c")`) {
		data, _ := json.Marshal(result)
		var got struct {
			Conditions []Condition
			Errors     []string
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Errors) != 0 || len(got.Conditions) != 2 {
			t.Fatalf("%s: %s", api, data)
		}
		for _, legacy := range []bool{false, true} {
			conditions := append([]Condition{}, got.Conditions...)
			if legacy {
				for i := range conditions {
					conditions[i].RHS = nil
				}
			}
			if deduped := DeduplicateConditions(append(conditions, conditions...)); len(deduped) != 2 {
				t.Errorf("%s legacy=%v lost predicates: %+v", api, legacy, deduped)
			}
		}
	}
}

func TestDeduplicateConditionsPreservesInvalidUTF8(t *testing.T) {
	for _, change := range []func(*Condition, string){
		func(c *Condition, s string) { c.Field = s }, func(c *Condition, s string) { c.SourceField = s },
		func(c *Condition, s string) { c.Operator = s }, func(c *Condition, s string) { c.Value = s }, func(c *Condition, s string) { c.RegexFlags = s },
		func(c *Condition, s string) { c.Alternatives = []string{s} },
		func(c *Condition, s string) { c.RHS = &Operand{Kind: OperandString, Value: s} },
		func(c *Condition, s string) {
			c.RHS = &Operand{Kind: OperandList, Items: []Operand{{Kind: OperandString, Value: s}}}
		},
		func(c *Condition, s string) { c.RHS = &Operand{Kind: OperandKind(s)} },
		func(c *Condition, s string) { c.RHS = &Operand{Wrapper: OperandWrapper(s)} },
		func(c *Condition, s string) { c.RHS = &Operand{RegexFlags: s} },
	} {
		var conditions []Condition
		for _, value := range []string{"\xff", "\xfe", "\ufffd"} {
			c := Condition{Field: "a", Operator: "=", Value: "x"}
			change(&c, value)
			conditions = append(conditions, c)
		}
		if got := DeduplicateConditions(conditions); !reflect.DeepEqual(got, conditions) {
			t.Fatalf("invalid UTF-8 predicates aliased: got %#v want %#v", got, conditions)
		}
		if got := DeduplicateConditions(append(append([]Condition{}, conditions...), conditions...)); !reflect.DeepEqual(got, conditions) {
			t.Fatalf("identical invalid-byte predicates did not deduplicate: got %#v want %#v", got, conditions)
		}
	}
}

func TestDeduplicateConditionsValidReplacementRuneStillDeduplicates(t *testing.T) {
	c := Condition{Field: "\ufffd", Operator: "=", Value: "\ufffd", RHS: &Operand{Kind: OperandList, Items: []Operand{{Kind: OperandString, Value: "\ufffd"}}}}
	if got := DeduplicateConditions([]Condition{c, c}); len(got) != 1 {
		t.Fatalf("valid replacement rune lost deduplication: %+v", got)
	}
}

func TestDeduplicateInvalidUTF8IdentityIncludesPositionAndLength(t *testing.T) {
	for _, conditions := range [][]Condition{
		{{Value: "\xff", RegexFlags: "\ufffd"}, {Value: "\ufffd", RegexFlags: "\xff"}},
		{{RHS: &Operand{Kind: OperandList, Items: []Operand{{Value: "\xff"}, {Value: "\ufffd"}}}}, {RHS: &Operand{Kind: OperandList, Items: []Operand{{Value: "\ufffd"}, {Value: "\xff"}}}}},
		{{Alternatives: []string{"\xff\xfe", "\xff"}}, {Alternatives: []string{"\xff", "\xfe\xff"}}},
	} {
		if got := DeduplicateConditions(append(append([]Condition{}, conditions...), conditions...)); !reflect.DeepEqual(got, conditions) {
			t.Fatalf("invalid-byte identity lost position or boundaries: got %#v want %#v", got, conditions)
		}
	}
}
