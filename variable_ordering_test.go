package leql

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

func orderingResults(q string) map[string]any {
	return map[string]any{"extract": ExtractConditions(q), "extract-context": ExtractConditionsContext(context.Background(), q), "analyze": AnalyzeQuery(q), "analyze-context": AnalyzeQueryContext(context.Background(), q)}
}

type orderingWire struct {
	Errors               []string             `json:"errors"`
	Conditions           []Condition          `json:"conditions"`
	Expression           *ConditionExpression `json:"expression"`
	ExpressionIncomplete bool                 `json:"expression_incomplete"`
}

func TestVariableOrderingDiagnostics(t *testing.T) {
	for _, op := range []string{"<", "<=", ">", ">="} {
		q := fmt.Sprintf("where(a %s ${VaR_2})", op)
		for name, result := range orderingResults(q) {
			b, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got orderingWire
			if err = json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			want := []string{fmt.Sprintf("variable reference is not supported with ordering operator %s: ${VaR_2}", op)}
			if !reflect.DeepEqual(got.Errors, want) {
				t.Errorf("%s %s errors=%v want=%v", name, q, got.Errors, want)
			}
			if got.Expression == nil || got.ExpressionIncomplete || len(got.Conditions) != 1 {
				t.Errorf("%s %s structure=%s", name, q, b)
				continue
			}
			c := got.Conditions[0]
			if c.Field != "a" || c.Operator != op || c.RHS == nil || c.RHS.Kind != OperandVariable || c.RHS.Value != "${VaR_2}" {
				t.Errorf("%s %s condition=%+v rhs=%+v", name, q, c, c.RHS)
			}
		}
	}
}

func TestVariableOrderingBoundaries(t *testing.T) {
	for _, tc := range []struct {
		query      string
		operators  []string
		references []string
		count      int
		wrapper    OperandWrapper
		negated    bool
		ip         bool
	}{
		{`where(a !< ${VaR_2})`, []string{"<"}, []string{"${VaR_2}"}, 1, "", true, false},
		{`where(a !<= ${VaR_2})`, []string{"<="}, []string{"${VaR_2}"}, 1, "", true, false},
		{`where(a !> ${VaR_2})`, []string{">"}, []string{"${VaR_2}"}, 1, "", true, false},
		{`where(a !>= ${VaR_2})`, []string{">="}, []string{"${VaR_2}"}, 1, "", true, false},
		{`where((a > ${VaR_2}))`, []string{">"}, []string{"${VaR_2}"}, 1, "", false, false},
		{`where(NOT (ALL(a,b) > ${VaR_2}))`, []string{">"}, []string{"${VaR_2}"}, 2, "", true, false},
		{`where(a NOT > ${VaR_2})`, []string{">"}, []string{"${VaR_2}"}, 1, "", true, false},
		{`where(a,b > ${VaR_2})`, []string{">"}, []string{"${VaR_2}"}, 2, "", false, false},
		{`where(ALL(a,b) > ${VaR_2})`, []string{">"}, []string{"${VaR_2}"}, 2, "", false, false},
		{`where(a > NOCASE(${VaR_2}))`, []string{">"}, []string{"${VaR_2}"}, 1, OperandNoCase, false, false},
		{`where(ALL(a,b) > NOCASE(${VaR_2}))`, []string{">"}, []string{"${VaR_2}"}, 2, OperandNoCase, false, false},
		{`where(a > IP(${VaR_2}))`, []string{">"}, []string{"${VaR_2}"}, 1, OperandIP, false, true},
		{`where(a > ${VaR_2} AND b < ${var_2})`, []string{">", "<"}, []string{"${VaR_2}", "${var_2}"}, 2, "", false, false},
	} {
		for name, result := range orderingResults(tc.query) {
			b, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got orderingWire
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			want := make([]string, 0, len(tc.operators)+1)
			for i, op := range tc.operators {
				want = append(want, fmt.Sprintf("variable reference is not supported with ordering operator %s: %s", op, tc.references[i]))
			}
			if tc.ip {
				want = append(want, "unsupported IP comparison operator: >")
			}
			if !reflect.DeepEqual(got.Errors, want) {
				t.Errorf("%s %s errors=%v want=%v", name, tc.query, got.Errors, want)
			}
			if got.Expression == nil || got.ExpressionIncomplete || len(got.Conditions) != tc.count {
				t.Errorf("%s %s structure=%s", name, tc.query, b)
				continue
			}
			if tc.count == 2 {
				wantOp := BooleanAnd
				if tc.query == `where(a,b > ${VaR_2})` || tc.query == `where(NOT (ALL(a,b) > ${VaR_2}))` {
					wantOp = BooleanOr
				}
				if got.Expression.Operator != wantOp || len(got.Expression.Children) != 2 {
					t.Errorf("%s %s expression=%+v", name, tc.query, got.Expression)
				}
			}
			for i, c := range got.Conditions {
				ref := tc.references[0]
				if len(tc.references) > 1 {
					ref = tc.references[i]
				}
				if c.Operator != tc.operators[min(i, len(tc.operators)-1)] || c.RHS == nil || c.RHS.Kind != OperandVariable || c.RHS.Value != ref || c.RHS.Wrapper != tc.wrapper || c.Negated != tc.negated {
					t.Errorf("%s %s condition=%+v rhs=%+v", name, tc.query, c, c.RHS)
				}
			}
		}
	}
}

func TestVariableOrderingControls(t *testing.T) {
	for _, tc := range []struct {
		query string
		kind  OperandKind
	}{
		{`where(${phrase})`, ""}, {`where(a=${v})`, OperandVariable}, {`where(a NOT IN [${v}])`, OperandList},
		{`where(a CONTAINS ${v})`, OperandVariable}, {`where(a > 3)`, OperandNumber},
		{`where(a="${v}")`, OperandString}, {`where(a=/${v}/)`, OperandRegex},
	} {
		for name, result := range orderingResults(tc.query) {
			b, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got orderingWire
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Errors) != 0 || got.Expression == nil || got.ExpressionIncomplete || len(got.Conditions) != 1 {
				t.Errorf("%s %s: %s", name, tc.query, b)
				continue
			}
			if tc.kind != "" && (got.Conditions[0].RHS == nil || got.Conditions[0].RHS.Kind != tc.kind) {
				t.Errorf("%s %s: %s", name, tc.query, b)
			}
		}
	}
}
