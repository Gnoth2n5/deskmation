package switchnode

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestDynamicOutputsAndAllMatches(t *testing.T) {
	rules := []interface{}{}
	for i := 0; i < 6; i++ {
		rules = append(rules, map[string]interface{}{"field": "kind", "operation": "equals", "value": "match"})
	}
	current := &model.Node{TypeVersion: 2, Parameters: map[string]interface{}{"rules": rules, "allMatchingOutputs": true}}
	output, err := (&SwitchNode{}).Execute(context.Background(), nil, current, []model.Item{{JSON: map[string]interface{}{"kind": "match"}}, {JSON: map[string]interface{}{"kind": "other"}}})
	if err != nil || len(output) != 7 {
		t.Fatalf("dynamic output count mismatch: %+v, %v", output, err)
	}
	for i := range output {
		if len(output[i]) != 1 {
			t.Fatalf("output %d is missing its item", i)
		}
	}
}
