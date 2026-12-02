package leql

import (
	"encoding/json"
	"testing"
)

func TestEventTypeRejectsIncompleteExpression(t *testing.T) {
	for _, expression := range []string{"", `,"expression":{"operator":"condition","condition_index":0}`} {
		var result ParseResult
		wire := `{"expression_incomplete":true,"conditions":[{"field":"EventID","operator":"=","value":"4688"}]` + expression + `}`
		if err := json.Unmarshal([]byte(wire), &result); err != nil {
			t.Fatal(err)
		}
		if got := GetEventTypeFromConditions(&result); got != "" {
			t.Fatalf("incomplete source expression proved event type %q: %s", got, wire)
		}
		result.ExpressionIncomplete = false
		if got := GetEventTypeFromConditions(&result); got != "windows_4688" {
			t.Fatalf("complete singleton lost compatibility: %q", got)
		}
	}
}
