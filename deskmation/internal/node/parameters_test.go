package node

import (
	"deskmation/internal/model"
	"testing"
)

func TestTypedOptionsUseNumericExpressionValues(t *testing.T) {
	properties := []model.PropertyDefinition{{Name: "amount", DisplayName: "Amount", Type: "number"}, {Name: "enabled", DisplayName: "Enabled", Type: "boolean"}}
	values, err := ResolveTypedParameters(properties, map[string]interface{}{"amount": "={{ 9 }}", "enabled": "{{ $json.enabled }}"}, []model.Item{{JSON: map[string]interface{}{"enabled": true}}}, model.NewExecutionContext(nil), false)
	if err != nil || values["amount"] != float64(9) || values["enabled"] != true {
		t.Fatalf("Typed values: %+v %v", values, err)
	}
}
