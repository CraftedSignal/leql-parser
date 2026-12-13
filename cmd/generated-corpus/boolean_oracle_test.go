package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	leql "github.com/craftedsignal/leql-parser"
	sigma "github.com/craftedsignal/sigma-parser"
	"reflect"
	"sync"
	"testing"
)

func TestProcessCasePreservesGroupedTruth(t *testing.T) {
	tc := generatedCase{ID: 1, Query: `where((user = "a" OR service = "b") AND action = "c")`, Expected: []expectedCondition{{Field: "user", Operator: "=", Value: "a"}, {Field: "service", Operator: "=", Value: "b"}, {Field: "action", Operator: "=", Value: "c"}}}
	tc.ExpectedExpression = &semanticExpr{kind: "and", left: &semanticExpr{kind: "or", left: &semanticExpr{kind: "predicate", condition: tc.Expected[0]}, right: &semanticExpr{kind: "predicate", condition: tc.Expected[1]}}, right: &semanticExpr{kind: "predicate", condition: tc.Expected[2]}}
	r := processCase(tc)
	if r.Failure != nil {
		t.Fatalf("processCase: %+v", r.Failure)
	}
	p := leql.ExtractConditions(r.BackLEQL)
	var eval func(*leql.ConditionExpression) bool
	eval = func(e *leql.ConditionExpression) bool {
		if e.Operator == leql.BooleanCondition {
			c := p.Conditions[e.ConditionIndex]
			v := c.Field == "user"
			if c.Negated {
				return !v
			}
			return v
		}
		v := e.Operator == leql.BooleanAnd
		for _, ch := range e.Children {
			x := eval(ch)
			if e.Operator == leql.BooleanAnd {
				v = v && x
			} else {
				v = v || x
			}
		}
		return v
	}
	if eval(p.Expression) {
		t.Fatalf("back expression true for user=true service=false action=false: %s", r.BackLEQL)
	}
}

func TestWrongAuthoredTopologyIsRejected(t *testing.T) {
	a := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "user", Operator: "=", Value: "a"}}
	b := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "service", Operator: "=", Value: "b"}}
	c := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "action", Operator: "=", Value: "c"}}
	tc := generatedCase{Query: `where((user="a" OR service="b") AND action="c")`, Expected: []expectedCondition{a.condition, b.condition, c.condition}, ExpectedExpression: &semanticExpr{kind: "or", left: a, right: &semanticExpr{kind: "and", left: b, right: c}}}
	r := processCase(tc)
	if r.Failure == nil || r.Entry != nil || r.Verification != nil {
		t.Fatalf("accepted wrong topology: %+v", r)
	}
}

func TestOracleTruthTables(t *testing.T) {
	a := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a", Operator: "=", Value: "yes"}}
	b := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "b", Operator: "=", Value: "yes"}}
	c := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "c", Operator: "=", Value: "yes"}}
	for _, tt := range []struct {
		name string
		root *semanticExpr
		want func(bool, bool, bool) bool
	}{
		{"grouped", &semanticExpr{kind: "and", left: &semanticExpr{kind: "or", left: a, right: b}, right: c}, func(a, b, c bool) bool { return (a || b) && c }},
		{"ungrouped", &semanticExpr{kind: "or", left: a, right: &semanticExpr{kind: "and", left: b, right: c}}, func(a, b, c bool) bool { return a || b && c }},
		{"not", &semanticExpr{kind: "not", child: &semanticExpr{kind: "and", left: a, right: b}}, func(a, b, c bool) bool { return !(a && b) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, v, err := newTruthOracle(tt.root)
			if err != nil {
				t.Fatal(err)
			}
			for mask := 0; mask < 1<<len(o.atoms); mask++ {
				facts := map[string]bool{}
				for i, atom := range o.atoms {
					facts[atom.field] = mask&(1<<i) != 0
				}
				want := tt.want(facts["a"], facts["b"], facts["c"])
				got := v[mask/64]&(1<<uint(mask%64)) != 0
				if got != want {
					t.Fatalf("mask %d got %t want %t", mask, got, want)
				}
			}
		})
	}
}

func TestOracleDomainBounds(t *testing.T) {
	makeTree := func(n int) *semanticExpr {
		var e *semanticExpr
		for i := 0; i < n; i++ {
			p := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: fmt.Sprintf("f%02d", i), Operator: "=", Value: "v"}}
			if e == nil {
				e = p
			} else {
				e = &semanticExpr{kind: "and", left: e, right: p}
			}
		}
		return e
	}
	if _, _, err := newTruthOracle(makeTree(16)); err != nil {
		t.Fatalf("16 atoms: %v", err)
	}
	if _, _, err := newTruthOracle(makeTree(17)); err == nil {
		t.Fatal("accepted 17 atoms")
	}
	if _, _, err := newTruthOracle(nil); err == nil {
		t.Fatal("accepted missing root")
	}
}

func TestOracleRejectsMalformedTrees(t *testing.T) {
	atom := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a", Operator: "=", Value: "v"}}
	o, _, err := newTruthOracle(atom)
	if err != nil {
		t.Fatal(err)
	}
	cases := []*leql.ConditionExpression{nil, {Operator: leql.BooleanCondition, ConditionIndex: 1}, {Operator: leql.BooleanAnd, Children: []*leql.ConditionExpression{{Operator: leql.BooleanCondition}}}, {Operator: "unexpected"}}
	for _, e := range cases {
		o.nodes = 0
		if _, err = o.leql(e, nil, 1); err == nil {
			t.Fatalf("accepted %+v", e)
		}
	}
}

func TestGeneratedOperatorFamilies(t *testing.T) {
	for _, op := range []string{"=", "!=", ">", ">=", "<", "<=", "contains", "icontains", "startswith", "istartswith", "in"} {
		for _, n := range []int{2, 3, 4} {
			cond := expectedCondition{Field: "user", Operator: op, Value: "alpha"}
			if op == ">" || op == ">=" || op == "<" || op == "<=" {
				cond.Field = "destination_port"
				cond.Value = "42"
			}
			if op == "in" {
				cond.Alternatives = []string{"alpha", "beta", "gamma", "delta"}[:n]
				cond.Negated = true
			}
			root := &semanticExpr{kind: "predicate", condition: cond}
			tc := generatedCase{Query: "where(" + renderLEQLSemanticExpr(nil, root) + ")", Expected: semanticExpected(root, false), ExpectedExpression: root}
			r := processCase(tc)
			if r.Failure != nil {
				t.Errorf("op=%s n=%d: %+v", op, n, r.Failure)
			}
		}
	}
}

func TestOracleRejectsBadSigmaTopology(t *testing.T) {
	a := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "user", Operator: "=", Value: "a"}}
	b := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "service", Operator: "=", Value: "b"}}
	c := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "action", Operator: "=", Value: "c"}}
	root := &semanticExpr{kind: "and", left: &semanticExpr{kind: "or", left: a, right: b}, right: c}
	o, want, err := newTruthOracle(root)
	if err != nil {
		t.Fatal(err)
	}
	rule := `title: bad
logsource:
  category: process_creation
detection:
  a: {user: a}
  b: {service: b}
  c: {action: c}
  condition: a or b and c
`
	parsed := sigma.ExtractConditions(rule)
	if len(parsed.Errors) != 0 {
		t.Fatal(parsed.Errors)
	}
	o.nodes = 0
	got, err := o.sigma(parsed.Expression, 1)
	if err != nil {
		t.Fatal(err)
	}
	if o.compare(want, got) == nil {
		t.Fatal("accepted wrong Sigma topology")
	}
}

func TestOracleRejectsUnsupportedPayloadsAndExtraAtoms(t *testing.T) {
	root := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a", Operator: "=", Value: "v"}}
	o, _, err := newTruthOracle(root)
	if err != nil {
		t.Fatal(err)
	}
	good := leql.ExtractConditions(`where(a="v")`)
	for _, mutate := range []func(*leql.Condition){func(c *leql.Condition) { c.RHS.Value = "wrong" }, func(c *leql.Condition) { c.RHS.Kind = leql.OperandVariable }, func(c *leql.Condition) { c.Operator = "unknown" }, func(c *leql.Condition) { c.Field = "extra" }} {
		p := leql.ExtractConditions(`where(a="v")`)
		mutate(&p.Conditions[0])
		o.nodes = 0
		if _, err = o.leql(p.Expression, p.Conditions, 1); err == nil {
			t.Fatalf("accepted %+v", p.Conditions[0])
		}
	}
	o.nodes = 0
	if _, err = o.leql(good.Expression, good.Conditions, 1); err != nil {
		t.Fatal(err)
	}
	for _, expr := range []*sigma.Expression{{Kind: sigma.ExpressionThreshold, Threshold: 2}, {Kind: sigma.ExpressionNot}, {Kind: sigma.ExpressionCondition, Condition: &sigma.Condition{Field: "a", Operator: "=", Value: "v", ValueReference: "other"}}, {Kind: sigma.ExpressionCondition, Condition: &sigma.Condition{Field: "a", Operator: "bogus", Value: "v"}}} {
		o.nodes = 0
		if _, err = o.sigma(expr, 1); err == nil {
			t.Fatalf("accepted %+v", expr)
		}
	}
}

func TestOracleStructuredAtomIdentity(t *testing.T) {
	a := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a|b", Operator: "=", Value: "c"}}
	b := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a", Operator: "=", Value: "b|c"}}
	o, _, err := newTruthOracle(&semanticExpr{kind: "and", left: a, right: b})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.atoms) != 2 {
		t.Fatalf("colliding atoms: %v", o.atoms)
	}
}

func TestOracleDepthAndNodeBounds(t *testing.T) {
	leaf := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a", Operator: "=", Value: "v"}}
	deep := leaf
	for i := 0; i < 63; i++ {
		deep = &semanticExpr{kind: "not", child: deep}
	}
	if _, _, err := newTruthOracle(deep); err != nil {
		t.Fatalf("depth 64: %v", err)
	}
	deep = &semanticExpr{kind: "not", child: deep}
	if _, _, err := newTruthOracle(deep); err == nil {
		t.Fatal("accepted depth 65")
	}
	var tree func(int) *semanticExpr
	tree = func(n int) *semanticExpr {
		if n == 1 {
			return leaf
		}
		return &semanticExpr{kind: "and", left: tree(n / 2), right: tree(n - n/2)}
	}
	n256 := &semanticExpr{kind: "not", child: &semanticExpr{kind: "not", child: tree(85)}}
	if _, _, err := newTruthOracle(n256); err != nil {
		t.Fatalf("256 nodes: %v", err)
	}
	n257 := &semanticExpr{kind: "not", child: n256}
	if _, _, err := newTruthOracle(n257); err == nil {
		t.Fatal("accepted 257 nodes")
	}

}

func TestParsedTreesAgainstAuthoredTruthTables(t *testing.T) {
	a := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a", Operator: "=", Value: "yes"}}
	b := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "b", Operator: "=", Value: "yes"}}
	c := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "c", Operator: "=", Value: "yes"}}
	for _, tt := range []struct {
		query string
		root  *semanticExpr
		want  func(bool, bool, bool) bool
	}{
		{`where((a=yes OR b=yes) AND c=yes)`, &semanticExpr{kind: "and", left: &semanticExpr{kind: "or", left: a, right: b}, right: c}, func(a, b, c bool) bool { return (a || b) && c }},
		{`where(a=yes AND (b=yes OR c=yes))`, &semanticExpr{kind: "and", left: a, right: &semanticExpr{kind: "or", left: b, right: c}}, func(a, b, c bool) bool { return a && (b || c) }},
		{`where(a=yes OR b=yes AND c=yes)`, &semanticExpr{kind: "or", left: a, right: &semanticExpr{kind: "and", left: b, right: c}}, func(a, b, c bool) bool { return a || b && c }},
		{`where(a=yes AND b=yes OR c=yes)`, &semanticExpr{kind: "or", left: &semanticExpr{kind: "and", left: a, right: b}, right: c}, func(a, b, c bool) bool { return a && b || c }},
		{`where(NOT (a=yes AND b=yes) OR c=yes)`, &semanticExpr{kind: "or", left: &semanticExpr{kind: "not", child: &semanticExpr{kind: "and", left: a, right: b}}, right: c}, func(a, b, c bool) bool { return !(a && b) || c }},
		{`where(NOT (a=yes OR b=yes) AND c=yes)`, &semanticExpr{kind: "and", left: &semanticExpr{kind: "not", child: &semanticExpr{kind: "or", left: a, right: b}}, right: c}, func(a, b, c bool) bool { return !(a || b) && c }},
	} {
		t.Run(tt.query, func(t *testing.T) {
			o, _, err := newTruthOracle(tt.root)
			if err != nil {
				t.Fatal(err)
			}
			src := leql.ExtractConditions(tt.query)
			yaml, err := leqlResultToSigmaYAML(1, src)
			if err != nil {
				t.Fatal(err)
			}
			sig := sigma.ExtractConditions(yaml)
			back, err := sigmaResultToLEQL(sig)
			if err != nil {
				t.Fatal(err)
			}
			bparse := leql.ExtractConditions(back)
			o.nodes = 0
			v1, e1 := o.leql(src.Expression, src.Conditions, 1)
			o.nodes = 0
			v2, e2 := o.sigma(sig.Expression, 1)
			o.nodes = 0
			v3, e3 := o.leql(bparse.Expression, bparse.Conditions, 1)
			if e1 != nil || e2 != nil || e3 != nil {
				t.Fatalf("%v %v %v", e1, e2, e3)
			}
			for mask := 0; mask < 8; mask++ {
				want := tt.want(mask&1 != 0, mask&2 != 0, mask&4 != 0)
				for _, v := range []truthVector{v1, v2, v3} {
					got := v[0]&(1<<uint(mask)) != 0
					if got != want {
						t.Fatalf("mask=%d got %t want %t", mask, got, want)
					}
				}
			}
		})
	}
}

func TestSeedAndConcurrentOutcomesRepeat(t *testing.T) {
	const count = 16
	serial := make([]runResult, count)
	for i := range serial {
		serial[i] = processID(4242, int64(i))
		if !reflect.DeepEqual(generateCase(4242, int64(i)), generateCase(4242, int64(i))) {
			t.Fatalf("case %d changed", i)
		}
	}
	parallel := make([]runResult, count)
	var wg sync.WaitGroup
	for i := range parallel {
		wg.Add(1)
		go func(i int) { defer wg.Done(); parallel[i] = processID(4242, int64(i)) }(i)
	}
	wg.Wait()
	if !reflect.DeepEqual(serial, parallel) {
		t.Fatal("per-ID outcomes depend on concurrency")
	}
}
func TestTranslationDoesNotMutateInput(t *testing.T) {
	p := leql.ExtractConditions(`where((a="x" OR b="y") AND c="z")`)
	before, _ := json.Marshal(p)
	y, err := leqlResultToSigmaYAML(1, p)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(p)
	if !bytes.Equal(before, after) {
		t.Fatal("LEQL input mutated")
	}
	s := sigma.ExtractConditions(y)
	before, _ = json.Marshal(s)
	_, err = sigmaResultToLEQL(s)
	if err != nil {
		t.Fatal(err)
	}
	after, _ = json.Marshal(s)
	if !bytes.Equal(before, after) {
		t.Fatal("Sigma input mutated")
	}
}

func TestNegationAndRepeatedAtoms(t *testing.T) {
	leaf := func(op string, neg bool, values ...string) *semanticExpr {
		c := expectedCondition{Field: "a", Operator: op, Value: "x", Negated: neg}
		if len(values) > 0 {
			c.Alternatives = values
		}
		return &semanticExpr{kind: "predicate", condition: c}
	}
	a := leaf("=", false)
	neq := leaf("!=", false)
	in := leaf("in", true, "x", "y")
	for _, tt := range []struct {
		name string
		root *semanticExpr
		want func(bool, bool) bool
	}{
		{"inequality", neq, func(x, y bool) bool { return !x }},
		{"negated membership", in, func(x, y bool) bool { return !(x || y) }},
		{"double not", &semanticExpr{kind: "not", child: &semanticExpr{kind: "not", child: a}}, func(x, y bool) bool { return x }},
		{"repeated", &semanticExpr{kind: "and", left: a, right: a}, func(x, y bool) bool { return x }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, v, err := newTruthOracle(tt.root)
			if err != nil {
				t.Fatal(err)
			}
			for mask := 0; mask < 1<<len(o.atoms); mask++ {
				facts := map[string]bool{}
				for i, atom := range o.atoms {
					facts[atom.value] = mask&(1<<i) != 0
				}
				want := tt.want(facts["x"], facts["y"])
				got := v[mask/64]&(1<<uint(mask%64)) != 0
				if got != want {
					t.Fatalf("mask=%d got %t want %t", mask, got, want)
				}
			}
		})
	}
}

type scriptedPicker struct {
	values []int
	pos    int
}

func (p *scriptedPicker) Intn(n int) int {
	if p.pos >= len(p.values) {
		panic("picker exhausted")
	}
	v := p.values[p.pos]
	p.pos++
	if v >= n {
		panic(fmt.Sprintf("choice %d >= %d at %d", v, n, p.pos))
	}
	return v
}
func (*scriptedPicker) Int63() int64 { return 0 }
func TestWrapperFourAndRequiredParentheses(t *testing.T) {
	p := &scriptedPicker{values: []int{0, 2, 0, 0, 0, 0, 1, 0, 0, 0, 0, 4, 0, 0, 2, 0, 0, 0, 0}}
	query, expected, root := generateLEQLSemanticQuery(p)
	if root.kind != "and" || root.left.kind != "or" || root.left.parenthesize {
		t.Fatalf("unexpected scripted expression %+v", root)
	}
	r := processCase(generatedCase{Query: query, Expected: expected, ExpectedExpression: root})
	if r.Failure != nil {
		t.Fatalf("%s: %+v", query, r.Failure)
	}
}

func TestAuthoredBooleanNodesRejectConditionPayload(t *testing.T) {
	a := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "a", Operator: "=", Value: "yes"}}
	b := &semanticExpr{kind: "predicate", condition: expectedCondition{Field: "b", Operator: "=", Value: "yes"}}
	payloads := []expectedCondition{{Field: "hidden"}, {Operator: "="}, {Value: "hidden"}, {Alternatives: []string{"hidden"}}, {Negated: true}}
	for _, kind := range []string{"and", "or", "not"} {
		makeRoot := func() *semanticExpr {
			if kind == "not" {
				return &semanticExpr{kind: kind, child: a, parenthesize: true}
			}
			return &semanticExpr{kind: kind, left: a, right: b, parenthesize: true}
		}
		oracle, _, err := newTruthOracle(makeRoot())
		if err != nil {
			t.Fatalf("valid %s: %v", kind, err)
		}
		for _, payload := range payloads {
			root := makeRoot()
			root.condition = payload
			if _, _, err := newTruthOracle(root); err == nil {
				t.Errorf("%s collector accepted extra payload %+v", kind, payload)
			}
			oracle.nodes = 0
			if _, err := oracle.semantic(root, 1); err == nil {
				t.Errorf("%s evaluator accepted extra payload %+v", kind, payload)
			}
		}
	}
	valid := &semanticExpr{kind: "and", left: a, right: b}
	tc := generatedCase{Query: `where(a="yes" AND b="yes")`, Expected: []expectedCondition{a.condition, b.condition}, ExpectedExpression: valid}
	if got := processCase(tc); got.Failure != nil || got.Entry == nil || got.Verification == nil {
		t.Fatalf("valid control: %+v", got)
	}
	tc.ExpectedExpression = &semanticExpr{kind: "and", left: a, right: b, condition: expectedCondition{Field: "hidden", Operator: "=", Value: "yes"}}
	got := processCase(tc)
	if got.Failure == nil || got.Failure.Stage != "oracle_domain" || got.Entry != nil || got.Verification != nil {
		t.Fatalf("accepted hidden predicate: %+v", got)
	}
}
