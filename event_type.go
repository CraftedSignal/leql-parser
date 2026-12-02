package leql

import "strings"

// The helper accepts caller-built/JSON results, without a context. Bound both
// structural work and inspected metadata independently of parser guarantees.
const eventTypeMaxItems = 4096
const eventTypeMaxDepth = 64
const eventTypeMaxBytes = 128 << 10

// A conflict is deliberately not Boolean false: EventID and EventCode may be
// different fields, and runtime coercions are outside this helper's contract.
// Never discard a conflicting branch as unsatisfiable and infer from another.
const eventTypeConflict = "conflict"

func eventTypeProof(result *ParseResult) string {
	if result == nil || result.ExpressionIncomplete || len(result.Errors) > 0 || result.Loose || len(result.Conditions) == 0 || len(result.Conditions) > eventTypeMaxItems {
		return ""
	}
	remaining := eventTypeMaxBytes
	items := eventTypeMaxItems
	for i := range result.Conditions {
		c := &result.Conditions[i]
		if !eventTypeMetadataBounded(c, &remaining, &items) {
			return ""
		}
	}
	if result.Expression == nil {
		// A flat list cannot recover parentheses or an omitted OR arm. Only an
		// unambiguous singleton remains compatible with legacy constructed results.
		if len(result.Conditions) != 1 || result.Conditions[0].LogicalOp != "" && result.Conditions[0].LogicalOp != "AND" {
			return ""
		}
		return eventTypeName(eventTypeAtom(&result.Conditions[0]))
	}
	seen := make(map[*ConditionExpression]bool)
	used := make([]bool, len(result.Conditions))
	var visit func(*ConditionExpression, int) (string, bool)
	visit = func(node *ConditionExpression, depth int) (string, bool) {
		if node == nil || depth > eventTypeMaxDepth || len(seen) >= eventTypeMaxItems || seen[node] {
			return "", false
		}
		seen[node] = true
		switch node.Operator {
		case BooleanCondition:
			i := node.ConditionIndex
			if len(node.Children) != 0 || i < 0 || i >= len(used) || used[i] {
				return "", false
			}
			used[i] = true
			return eventTypeAtom(&result.Conditions[i]), true
		case BooleanAnd, BooleanOr:
			if node.ConditionIndex != 0 || len(node.Children) < 2 || len(node.Children) > eventTypeMaxItems {
				return "", false
			}
			var proof string
			for i, child := range node.Children {
				next, ok := visit(child, depth+1)
				if !ok {
					return "", false
				}
				if i == 0 {
					proof = next
					continue
				}
				if node.Operator == BooleanOr {
					if proof != next || proof == eventTypeConflict {
						proof = ""
					}
				} else if proof == eventTypeConflict || next == eventTypeConflict || proof != "" && next != "" && proof != next {
					proof = eventTypeConflict
				} else if proof == "" {
					proof = next
				}
			}
			return proof, true
		default:
			return "", false
		}
	}
	proof, ok := visit(result.Expression, 0)
	if !ok {
		return ""
	}
	for _, referenced := range used {
		if !referenced {
			return ""
		}
	}
	return eventTypeName(proof)
}

func eventTypeMetadataBounded(c *Condition, remaining, items *int) bool {
	if *items <= 0 || len(c.Alternatives) > *items-1 {
		return false
	}
	*items -= 1 + len(c.Alternatives)
	take := func(s string) bool {
		if len(s) > *remaining {
			return false
		}
		*remaining -= len(s)
		return true
	}
	for _, s := range []string{c.Field, c.Operator, c.Value, c.RegexFlags, c.LogicalOp, c.SourceField} {
		if !take(s) {
			return false
		}
	}
	if len(c.Alternatives) > eventTypeMaxItems {
		return false
	}
	for _, s := range c.Alternatives {
		if !take(s) {
			return false
		}
	}
	if c.RHS == nil {
		return true
	}
	root := c.RHS
	if len(root.Items) > *items {
		return false
	}
	*items -= len(root.Items)
	valid := func(o *Operand) bool {
		if o.Wrapper != "" && o.Wrapper != OperandNoCase && o.Wrapper != OperandIP {
			return false
		}
		if !take(string(o.Kind)) || !take(o.Value) || !take(o.RegexFlags) || !take(string(o.Wrapper)) {
			return false
		}
		switch o.Kind {
		case OperandString, OperandNumber, OperandField, OperandRegex, OperandVariable, OperandCIDR, OperandTimeUnit, OperandList:
			return true
		default:
			return false
		}
	}
	if !valid(root) {
		return false
	}
	if root.Kind != OperandList && len(root.Items) != 0 {
		return false
	}
	for i := range root.Items {
		o := &root.Items[i]
		if o.Kind == OperandList || len(o.Items) != 0 || !valid(o) {
			return false
		}
	}
	return true
}

func eventTypeAtom(c *Condition) string {
	if c.Loose || c.Negated || c.IsComputed || c.RegexFlags != "" || !strings.EqualFold(c.Field, "EventID") && !strings.EqualFold(c.Field, "EventCode") {
		return ""
	}
	if c.Operator != "=" && c.Operator != "in" && c.Operator != "iin" {
		return ""
	}
	var value string
	add := func(v string) bool {
		if eventTypeName(v) == "" || value != "" && value != v {
			return false
		}
		value = v
		return true
	}
	if c.RHS != nil {
		literal := func(o *Operand) bool {
			return (o.Kind == OperandString || o.Kind == OperandNumber) && o.Wrapper == "" && o.RegexFlags == "" && len(o.Items) == 0 && add(o.Value)
		}
		if c.RHS.Kind == OperandList {
			if c.Operator == "=" || len(c.RHS.Items) == 0 || c.RHS.Wrapper != "" || c.RHS.RegexFlags != "" {
				return ""
			}
			for i := range c.RHS.Items {
				if !literal(&c.RHS.Items[i]) {
					return ""
				}
			}
		} else if c.Operator != "=" || !literal(c.RHS) {
			return ""
		}
	} else {
		if !add(c.Value) {
			return ""
		}
	}
	// Alternatives are OR alternatives, never permission to select Value alone.
	for _, v := range c.Alternatives {
		if !add(v) {
			return ""
		}
	}
	return value
}

func eventTypeName(id string) string {
	switch id {
	case "4688", "4624", "4625", "4720":
		return "windows_" + id
	case "1", "3":
		return "sysmon_" + id
	default:
		return ""
	}
}
