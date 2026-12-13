package main

import (
	"fmt"
	leql "github.com/craftedsignal/leql-parser"
	sigma "github.com/craftedsignal/sigma-parser"
	"sort"
	"strings"
)

type truthAtom struct{ field, op, value string }
type truthOracle struct {
	atoms []truthAtom
	index map[truthAtom]int
	words int
	tail  uint64
	nodes int
	basis []truthVector
}
type truthVector []uint64

func (o *truthOracle) visit(depth int) error {
	o.nodes++
	if depth > 64 || o.nodes > 256 {
		return fmt.Errorf("oracle tree exceeds depth 64 or 256 nodes")
	}
	return nil
}
func oracleAtoms(field, op, value string, alternatives []string, neg bool) ([]truthAtom, bool, error) {
	if field == "" {
		return nil, false, fmt.Errorf("empty field")
	}
	switch strings.ToLower(op) {
	case "=", "==", "!=", "in", "iin", "contains", "icontains", "startswith", "istartswith", ">", ">=", "<", "<=":
	default:
		return nil, false, fmt.Errorf("unsupported operator %q", op)
	}
	op, neg = canonicalLEQLOperator(op, neg)
	values := conditionValues(value, alternatives)
	if len(values) == 0 {
		return nil, false, fmt.Errorf("missing value")
	}
	out := make([]truthAtom, 0, len(values))
	for _, v := range values {
		out = append(out, truthAtom{strings.ToLower(field), op, canonicalValue(v)})
	}
	return out, neg, nil
}
func (o *truthOracle) leaf(atoms []truthAtom, neg bool, depth int) (truthVector, error) {
	v := make(truthVector, o.words)
	for _, a := range atoms {
		if err := o.visit(depth); err != nil {
			return nil, err
		}
		idx, ok := o.index[a]
		if !ok {
			return nil, fmt.Errorf("unexpected atom %+v", a)
		}
		for i := range v {
			v[i] |= o.basis[idx][i]
		}
	}
	if neg {
		o.invert(v)
	}
	return v, nil
}
func (o *truthOracle) invert(v truthVector) {
	for i := range v {
		v[i] = ^v[i]
	}
	v[len(v)-1] &= o.tail
}
func combine(a, b truthVector, and bool) {
	for i := range a {
		if and {
			a[i] &= b[i]
		} else {
			a[i] |= b[i]
		}
	}
}

// validateAuthoredShape checks semantic payload ownership independently of rendering metadata.
func validateAuthoredShape(e *semanticExpr) error {
	if e == nil {
		return fmt.Errorf("missing authored expression")
	}
	switch e.kind {
	case "predicate":
		if e.left != nil || e.right != nil || e.child != nil {
			return fmt.Errorf("invalid authored leaf")
		}
	case "and", "or", "not":
		c := e.condition
		if c.Field != "" || c.Operator != "" || c.Value != "" || len(c.Alternatives) != 0 || c.Negated {
			return fmt.Errorf("condition payload on authored %s", e.kind)
		}
		if e.kind == "not" {
			if e.child == nil || e.left != nil || e.right != nil {
				return fmt.Errorf("invalid authored not")
			}
		} else if e.child != nil || e.left == nil || e.right == nil {
			return fmt.Errorf("invalid authored group")
		}
	default:
		return fmt.Errorf("unknown authored kind %q", e.kind)
	}
	return nil
}
func (o *truthOracle) semantic(e *semanticExpr, depth int) (truthVector, error) {
	if err := o.visit(depth); err != nil {
		return nil, err
	}
	if err := validateAuthoredShape(e); err != nil {
		return nil, err
	}
	switch e.kind {
	case "predicate":
		if len(e.condition.Alternatives) > 0 && e.condition.Value != e.condition.Alternatives[0] {
			return nil, fmt.Errorf("contradictory authored alternatives")
		}
		a, n, err := oracleAtoms(e.condition.Field, e.condition.Operator, e.condition.Value, e.condition.Alternatives, e.condition.Negated)
		if err != nil {
			return nil, err
		}
		return o.leaf(a, n, depth)
	case "not":
		v, err := o.semantic(e.child, depth+1)
		if err == nil {
			o.invert(v)
		}
		return v, err
	case "and", "or":
		a, err := o.semantic(e.left, depth+1)
		if err != nil {
			return nil, err
		}
		b, err := o.semantic(e.right, depth+1)
		if err != nil {
			return nil, err
		}
		combine(a, b, e.kind == "and")
		return a, nil
	default:
		return nil, fmt.Errorf("unknown authored kind %q", e.kind)
	}
}
func newTruthOracle(e *semanticExpr) (*truthOracle, truthVector, error) {
	set := map[truthAtom]bool{}
	nodes := 0
	var collect func(*semanticExpr, int) error
	collect = func(e *semanticExpr, d int) error {
		nodes++
		if e == nil || d > 64 || nodes > 256 {
			return fmt.Errorf("invalid or oversized authored expression")
		}
		if err := validateAuthoredShape(e); err != nil {
			return err
		}
		switch e.kind {
		case "predicate":
			a, _, err := oracleAtoms(e.condition.Field, e.condition.Operator, e.condition.Value, e.condition.Alternatives, e.condition.Negated)
			if err != nil {
				return err
			}
			nodes += len(a)
			for _, v := range a {
				set[v] = true
			}
			if nodes > 256 {
				return fmt.Errorf("too many nodes")
			}
		case "not":
			return collect(e.child, d+1)
		case "and", "or":
			if err := collect(e.left, d+1); err != nil {
				return err
			}
			return collect(e.right, d+1)
		default:
			return fmt.Errorf("unknown authored kind")
		}
		return nil
	}
	if err := collect(e, 1); err != nil {
		return nil, nil, err
	}
	if len(set) > 16 {
		return nil, nil, fmt.Errorf("more than 16 atoms")
	}
	o := &truthOracle{index: map[truthAtom]int{}}
	for a := range set {
		o.atoms = append(o.atoms, a)
	}
	sort.Slice(o.atoms, func(i, j int) bool {
		a, b := o.atoms[i], o.atoms[j]
		if a.field != b.field {
			return a.field < b.field
		}
		if a.op != b.op {
			return a.op < b.op
		}
		return a.value < b.value
	})
	for i, a := range o.atoms {
		o.index[a] = i
	}
	count := 1 << len(o.atoms)
	o.words = (count + 63) / 64
	o.tail = ^uint64(0)
	if count%64 != 0 {
		o.tail = (uint64(1) << uint(count%64)) - 1
	}
	o.basis = make([]truthVector, len(o.atoms))
	for i := range o.basis {
		o.basis[i] = make(truthVector, o.words)
		for n := 0; n < count; n++ {
			if n&(1<<i) != 0 {
				o.basis[i][n/64] |= 1 << uint(n%64)
			}
		}
	}
	v, err := o.semantic(e, 1)
	return o, v, err
}
func (o *truthOracle) leql(e *leql.ConditionExpression, cs []leql.Condition, d int) (truthVector, error) {
	if err := o.visit(d); err != nil {
		return nil, err
	}
	if e == nil {
		return nil, fmt.Errorf("missing LEQL expression")
	}
	switch e.Operator {
	case leql.BooleanCondition:
		if len(e.Children) != 0 || e.ConditionIndex < 0 || e.ConditionIndex >= len(cs) {
			return nil, fmt.Errorf("invalid LEQL leaf")
		}
		c := cs[e.ConditionIndex]
		if c.RHS == nil || c.Loose || c.IsComputed || c.SourceField != "" || c.PipeStage != 0 || c.RegexFlags != "" {
			return nil, fmt.Errorf("unsupported LEQL payload")
		}
		var check func(leql.Operand) bool
		check = func(v leql.Operand) bool {
			if v.Wrapper != "" || v.RegexFlags != "" {
				return false
			}
			if v.Kind == leql.OperandList {
				if len(v.Items) == 0 || v.Value != "" {
					return false
				}
				for _, x := range v.Items {
					if x.Kind == leql.OperandList || !check(x) {
						return false
					}
				}
				return true
			}
			return (v.Kind == leql.OperandString || v.Kind == leql.OperandNumber) && len(v.Items) == 0
		}
		if !check(*c.RHS) {
			return nil, fmt.Errorf("unsupported LEQL operand")
		}
		if c.RHS.Kind == leql.OperandList {
			if (c.Operator != "in" && c.Operator != "iin") || canonicalValue(c.Value) != canonicalValue(strings.Join(c.Alternatives, ", ")) {
				return nil, fmt.Errorf("contradictory LEQL list projection")
			}
			if len(c.Alternatives) != len(c.RHS.Items) {
				return nil, fmt.Errorf("contradictory LEQL list")
			}
			for i, item := range c.RHS.Items {
				if canonicalValue(item.Value) != canonicalValue(c.Alternatives[i]) {
					return nil, fmt.Errorf("contradictory LEQL list")
				}
			}
		} else if len(c.Alternatives) != 0 || canonicalValue(c.RHS.Value) != canonicalValue(c.Value) {
			return nil, fmt.Errorf("contradictory LEQL scalar")
		}
		a, n, err := oracleAtoms(c.Field, c.Operator, c.Value, c.Alternatives, c.Negated)
		if err != nil {
			return nil, err
		}
		return o.leaf(a, n, d)
	case leql.BooleanAnd, leql.BooleanOr:
		if len(e.Children) < 2 {
			return nil, fmt.Errorf("invalid LEQL arity")
		}
		var result truthVector
		for _, ch := range e.Children {
			v, err := o.leql(ch, cs, d+1)
			if err != nil {
				return nil, err
			}
			if result == nil {
				result = v
			} else {
				combine(result, v, e.Operator == leql.BooleanAnd)
			}
		}
		return result, nil
	default:
		return nil, fmt.Errorf("unknown LEQL operator")
	}
}
func (o *truthOracle) sigma(e *sigma.Expression, d int) (truthVector, error) {
	if err := o.visit(d); err != nil {
		return nil, err
	}
	if e == nil || e.Threshold != 0 {
		return nil, fmt.Errorf("invalid Sigma expression")
	}
	switch e.Kind {
	case sigma.ExpressionCondition:
		if e.Condition == nil || len(e.Children) != 0 {
			return nil, fmt.Errorf("invalid Sigma leaf")
		}
		c := e.Condition
		if c.NumberText != "" || c.WildcardValue != nil || c.CaseSensitive || c.SourceField != "" || c.PipeStage != 0 || c.BoolValue != "" || c.NullTest || c.ValueReference != "" || c.BinaryValue != nil || c.Expansion != nil || c.DatePart != "" || c.RequiresExpansion || c.IsComputed || c.Multiline || c.DotAll {
			return nil, fmt.Errorf("unsupported Sigma payload")
		}
		if len(c.Alternatives) > 0 && canonicalValue(c.Value) != canonicalValue(c.Alternatives[0]) {
			return nil, fmt.Errorf("contradictory Sigma alternatives")
		}
		a, n, err := oracleAtoms(c.Field, c.Operator, c.Value, c.Alternatives, c.Negated)
		if err != nil {
			return nil, err
		}
		return o.leaf(a, n, d)
	case sigma.ExpressionNot:
		if e.Condition != nil || len(e.Children) != 1 {
			return nil, fmt.Errorf("invalid Sigma not")
		}
		v, err := o.sigma(e.Children[0], d+1)
		if err == nil {
			o.invert(v)
		}
		return v, err
	case sigma.ExpressionAnd, sigma.ExpressionOr:
		if e.Condition != nil || len(e.Children) < 2 {
			return nil, fmt.Errorf("invalid Sigma group")
		}
		var result truthVector
		for _, ch := range e.Children {
			v, err := o.sigma(ch, d+1)
			if err != nil {
				return nil, err
			}
			if result == nil {
				result = v
			} else {
				combine(result, v, e.Kind == sigma.ExpressionAnd)
			}
		}
		return result, nil
	default:
		return nil, fmt.Errorf("unsupported Sigma kind")
	}
}
func (o *truthOracle) compare(want, got truthVector) error {
	for i := range want {
		diff := want[i] ^ got[i]
		if diff != 0 {
			for j := 0; j < 64; j++ {
				if diff&(1<<uint(j)) != 0 {
					n := i*64 + j
					return fmt.Errorf("assignment %d atoms %v: expected %t actual %t", n, o.atoms, want[i]&(1<<uint(j)) != 0, got[i]&(1<<uint(j)) != 0)
				}
			}
		}
	}
	return nil
}
