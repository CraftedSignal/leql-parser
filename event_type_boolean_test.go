package leql

import (
	"context"
	"encoding/json"
	"testing"
)

func TestEventTypeBooleanProof(t *testing.T) {
	for _, tt := range []struct{ query, want string }{
		{`where(EventID=4688 OR User=admin)`, ""},
		{`where((EventID=4688 AND User=admin) OR User=root)`, ""},
		{`where(EventID=4688 AND (User=admin OR User=root))`, "windows_4688"},
		{`where((EventID=4688 AND User=admin) OR (EventID=4688 AND User=root))`, "windows_4688"},
		{`where(EventID=4688 OR EventID=4624 AND User=admin)`, ""},
		{`where(NOT (EventID=4688 OR User=admin))`, ""},
		{`where(NOT (EventID!=4688 OR User=admin))`, ""},
		{`where(NOT NOT EventID=4688)`, "windows_4688"},
		{`where(EventID=4688 OR /opaque/)`, ""},
		{`where(EventID=4688 OR ${unknown})`, ""},
		{`where(EventID IN [4688,4624])`, ""},
		{`where(EventID IN [4688,4688])`, "windows_4688"},
		{`where(EventID IN [4688,/4688/])`, ""},
	} {
		t.Run(tt.query, func(t *testing.T) {
			for _, r := range []*ParseResult{ExtractConditions(tt.query), ExtractConditionsContext(context.Background(), tt.query), ExtractConditionsWithOptions(tt.query, Options{KnownFields: []string{"User"}}), ExtractConditionsContextWithOptions(context.Background(), tt.query, Options{KnownFields: []string{"User"}})} {
				if len(r.Errors) > 0 {
					t.Fatalf("unexpected errors: %v", r.Errors)
				}
				if got := GetEventTypeFromConditions(r); got != tt.want {
					t.Errorf("got %q, want %q", got, tt.want)
				}
				data, err := json.Marshal(r)
				if err != nil {
					t.Fatal(err)
				}
				var clone ParseResult
				if err = json.Unmarshal(data, &clone); err != nil {
					t.Fatal(err)
				}
				if got := GetEventTypeFromConditions(&clone); got != tt.want {
					t.Errorf("JSON got %q, want %q", got, tt.want)
				}
			}
		})
	}
}

func TestEventTypeUntrustedProof(t *testing.T) {
	leaf := func(i int) *ConditionExpression {
		return &ConditionExpression{Operator: BooleanCondition, ConditionIndex: i}
	}
	condition := Condition{Field: "EventID", Operator: "=", Value: "4688"}
	cycle := &ConditionExpression{Operator: BooleanAnd}
	cycle.Children = []*ConditionExpression{leaf(0), cycle}
	shared := leaf(0)
	deep := leaf(0)
	for range 200 {
		deep = &ConditionExpression{Operator: BooleanAnd, Children: []*ConditionExpression{deep, leaf(0)}}
	}
	for name, r := range map[string]*ParseResult{
		"errors":              {Conditions: []Condition{condition}, Expression: leaf(0), Errors: []string{"recovery"}},
		"cycle":               {Conditions: []Condition{condition}, Expression: cycle},
		"shared":              {Conditions: []Condition{condition}, Expression: &ConditionExpression{Operator: BooleanOr, Children: []*ConditionExpression{shared, shared}}},
		"deep":                {Conditions: []Condition{condition}, Expression: deep},
		"index":               {Conditions: []Condition{condition}, Expression: leaf(1)},
		"operator":            {Conditions: []Condition{condition}, Expression: &ConditionExpression{Operator: "not"}},
		"missing child":       {Conditions: []Condition{condition}, Expression: &ConditionExpression{Operator: BooleanAnd, Children: []*ConditionExpression{leaf(0), nil}}},
		"leaf children":       {Conditions: []Condition{condition}, Expression: &ConditionExpression{Operator: BooleanCondition, Children: []*ConditionExpression{leaf(0)}}},
		"unreferenced":        {Conditions: []Condition{condition, condition}, Expression: leaf(0)},
		"ambiguous legacy":    {Conditions: []Condition{condition, {Field: "User", Operator: "=", Value: "admin", LogicalOp: "OR"}}},
		"legacy alternatives": {Conditions: []Condition{{Field: "EventID", Operator: "=", Value: "4688", Alternatives: []string{"4688", "4624"}}}},
		"typed field":         {Conditions: []Condition{{Field: "EventID", Operator: "=", Value: "4688", RHS: &Operand{Kind: OperandField, Value: "4688"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := GetEventTypeFromConditions(r); got != "" {
				t.Errorf("got %q", got)
			}
		})
	}
	if got := GetEventTypeFromConditions(&ParseResult{Conditions: []Condition{condition}}); got != "windows_4688" {
		t.Errorf("legacy singleton: %q", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := GetEventTypeFromConditions(ExtractConditionsContext(ctx, `where(EventID=4688)`)); got != "" {
		t.Errorf("canceled: %q", got)
	}
}

// Independent truth cases use present scalar EventID and Boolean user facts.
// A type may be returned only if every matching assignment has that EventID.
// The expected functions do not inspect either parser tree or helper proof.
func TestEventTypeIndependentTruth(t *testing.T) {
	for _, tt := range []struct {
		query string
		match func(string, bool, bool) bool
	}{
		{`where(EventID=4688 OR a=yes)`, func(id string, a, b bool) bool { return id == "4688" || a }},
		{`where(EventID=4688 AND (a=yes OR b=yes))`, func(id string, a, b bool) bool { return id == "4688" && (a || b) }},
		{`where((EventID=4688 AND a=yes) OR (EventID=4688 AND b=yes))`, func(id string, a, b bool) bool { return id == "4688" && (a || b) }},
		{`where(EventID=4688 OR EventID=4624 AND a=yes)`, func(id string, a, b bool) bool { return id == "4688" || id == "4624" && a }},
		{`where(NOT (EventID=4688 OR a=yes))`, func(id string, a, b bool) bool { return id != "4688" && !a }},
	} {
		wantID := ""
		multiple := false
		for _, id := range []string{"4688", "4624", "9999"} {
			for mask := 0; mask < 4; mask++ {
				if tt.match(id, mask&1 != 0, mask&2 != 0) {
					if wantID != "" && wantID != id {
						multiple = true
					}
					wantID = id
				}
			}
		}
		want := ""
		if !multiple {
			want = eventTypeName(wantID)
		}
		if got := GetEventTypeFromConditions(ExtractConditions(tt.query)); got != want {
			t.Errorf("%s: %q want %q", tt.query, got, want)
		}
	}
}

func TestEventTypeProofLimits(t *testing.T) {
	for _, configure := range []func(*parseLimits){
		func(l *parseLimits) { l.maxInputBytes = 4 }, func(l *parseLimits) { l.maxTokens = 2 },
		func(l *parseLimits) { l.maxWork = 1 }, func(l *parseLimits) { l.maxOutputItems = 1 },
	} {
		limits := defaultParseLimits()
		configure(&limits)
		r := extractConditionsContext(context.Background(), `where(EventID=4688 AND User=admin)`, limits)
		if len(r.Errors) == 0 {
			t.Fatal("expected budget error")
		}
		if got := GetEventTypeFromConditions(r); got != "" {
			t.Errorf("limited inference %q", got)
		}
	}
	huge := &ParseResult{Conditions: make([]Condition, eventTypeMaxItems+1)}
	if got := GetEventTypeFromConditions(huge); got != "" {
		t.Errorf("oversized inference %q", got)
	}
	r := ExtractConditions(`where(EventID=4688)`)
	r.Conditions[0].SourceField = string(make([]byte, eventTypeMaxBytes+1))
	if got := GetEventTypeFromConditions(r); got != "" {
		t.Errorf("oversized metadata %q", got)
	}
}

func TestEventTypeConservativeBranchesAndMetadata(t *testing.T) {
	for _, tt := range []struct{ query, want string }{
		{`where((EventID=4688 AND EventCode=4624) OR EventID=4624)`, ""},
		{`where(EventID=4688 AND EventCode=4624)`, ""},
		{`where(EventID=4688 AND ${unknown})`, "windows_4688"},
		{`where(EventID=4688 AND /opaque/)`, "windows_4688"},
		{`where(EventID=4688 OR EventID=4688)`, "windows_4688"},
		{`where(EventID IIN [4688])`, "windows_4688"},
		{`where(EventID IN [${unknown},4688])`, ""},
		{`where(EventID=4688, loose)`, ""},
	} {
		r := ExtractConditions(tt.query)
		if len(r.Errors) != 0 {
			t.Fatalf("%s: %v", tt.query, r.Errors)
		}
		if got := GetEventTypeFromConditions(r); got != tt.want {
			t.Errorf("%s: got %q want %q", tt.query, got, tt.want)
		}
	}
	for name, c := range map[string]Condition{
		"list wrapper":       {Field: "EventID", Operator: "in", RHS: &Operand{Kind: OperandList, Wrapper: OperandIP, Items: []Operand{{Kind: OperandNumber, Value: "4688"}}}},
		"unknown kind":       {Field: "EventID", Operator: "=", RHS: &Operand{Kind: "unknown", Value: "4688"}},
		"typed scalar set":   {Field: "EventID", Operator: "in", RHS: &Operand{Kind: OperandNumber, Value: "4688"}},
		"wrapped literal":    {Field: "EventID", Operator: "=", RHS: &Operand{Kind: OperandString, Value: "4688", Wrapper: OperandIP}},
		"large alternatives": {Field: "EventID", Operator: "=", Value: "4688", Alternatives: make([]string, eventTypeMaxItems)},
	} {
		t.Run(name, func(t *testing.T) {
			if got := GetEventTypeFromConditions(&ParseResult{Conditions: []Condition{c}}); got != "" {
				t.Errorf("got %q", got)
			}
		})
	}
	r := ExtractConditions(`where(EventID=4688 AND User=admin)`)
	for i := range r.Conditions {
		r.Conditions[i].Alternatives = make([]string, eventTypeMaxItems/2)
		for j := range r.Conditions[i].Alternatives {
			r.Conditions[i].Alternatives[j] = r.Conditions[i].Value
		}
	}
	if got := GetEventTypeFromConditions(r); got != "" {
		t.Errorf("global metadata item budget: %q", got)
	}
}
