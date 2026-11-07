package ifcondition

import (
	"deskmation/internal/model"
	"testing"
)

func TestTypedConditionsAndExpressions(t *testing.T) {
	item := model.Item{JSON: map[string]interface{}{"value": int64(9007199254740993), "text": "EXAMPLE", "enabled": false}}
	for _, rule := range []ConditionRule{
		{Field: "value", Operation: "greaterThan", Value: "9007199254740992", DataType: "number"},
		{Field: "{{ $json.text }}", Operation: "equals", Value: "example", IgnoreCase: true},
		{Field: "enabled", Operation: "equals", Value: "false", DataType: "boolean"},
	} {
		match, err := EvaluateCondition(item, []model.Item{item}, nil, rule)
		if err != nil || !match {
			t.Fatalf("condition failed: %+v, %v", rule, err)
		}
	}
	if _, err := EvaluateCondition(item, nil, nil, ConditionRule{Field: "text", Operation: "regex", Value: "["}); err == nil {
		t.Fatal("invalid patterns must report an error")
	}
}
