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

func TestHiddenOptionsKeepTheirSavedExpressions(t *testing.T) {
	properties := []model.PropertyDefinition{{Name: "unused", DisplayName: "Unused", Type: "options", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"enabled": {true}}}}}
	values, err := ResolveTypedParameters(properties, map[string]interface{}{"enabled": false, "unused": "{{ missingValue() }}"}, nil, model.NewExecutionContext(nil), false)
	if err != nil || values["unused"] != "{{ missingValue() }}" {
		t.Fatalf("Hidden options must stay unevaluated: %+v, %v", values, err)
	}
}
