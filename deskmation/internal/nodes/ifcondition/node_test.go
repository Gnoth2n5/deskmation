package ifcondition

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestIfCondition_Evaluations(t *testing.T) {
	nodeHandler := &IfConditionNode{}

	tests := []struct {
		name          string
		field         string
		op            string
		val           string
		input         map[string]interface{}
		expectInTrue  bool
		expectInFalse bool
	}{
		{
			name:         "Equals True",
			field:        "statusCode",
			op:           "equals",
			val:          "200",
			input:        map[string]interface{}{"statusCode": 200},
			expectInTrue: true,
		},
		{
			name:          "Equals False",
			field:         "statusCode",
			op:            "equals",
			val:           "200",
			input:         map[string]interface{}{"statusCode": 404},
			expectInFalse: true,
		},
		{
			name:         "Greater Than",
			field:        "count",
			op:           "greaterThan",
			val:          "10",
			input:        map[string]interface{}{"count": 15},
			expectInTrue: true,
		},
		{
			name:         "Nested Field Contains",
			field:        "data.user.email",
			op:           "contains",
			val:          "@example.com",
			input:        map[string]interface{}{"data": map[string]interface{}{"user": map[string]interface{}{"email": "alice@example.com"}}},
			expectInTrue: true,
		},
		{
			name:         "Is Empty on Nil",
			field:        "missingField",
			op:           "isEmpty",
			val:          "",
			input:        map[string]interface{}{"other": "val"},
			expectInTrue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodeConfig := &model.Node{
				ID:   "if_node",
				Type: "deskmation.if",
				Parameters: map[string]interface{}{
					"field":     tt.field,
					"operation": tt.op,
					"value":     tt.val,
				},
			}

			items := []model.Item{{JSON: tt.input}}
			res, err := nodeHandler.Execute(context.Background(), nil, nodeConfig, items)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if len(res) != 2 {
				t.Fatalf("Expected 2 outputs [true, false], got %d", len(res))
			}

			if tt.expectInTrue && len(res[0]) != 1 {
				t.Errorf("Expected item in True port, but got none")
			}
			if tt.expectInFalse && len(res[1]) != 1 {
				t.Errorf("Expected item in False port, but got none")
			}
		})
	}
}
