package ifcondition

import (
	"testing"

	"deskmation/internal/model"
)

func TestUnaryConditionsIgnoreCompareValues(t *testing.T) {
	item := model.Item{JSON: map[string]interface{}{"present": "hello", "empty": ""}}
	for _, test := range []struct{ operation, field string }{
		{"exists", "present"}, {"notExists", "missing"}, {"isEmpty", "empty"}, {"isNotEmpty", "present"},
	} {
		matched, err := EvaluateCondition(item, []model.Item{item}, nil, ConditionRule{Field: test.field, Operation: test.operation, Value: "{{ missingValue() }}", DataType: "number"})
		if err != nil || !matched {
			t.Fatalf("%s must use only the field: %v, %v", test.operation, matched, err)
		}
	}
}
