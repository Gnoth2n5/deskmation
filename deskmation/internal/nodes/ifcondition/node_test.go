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
		{
			name:         "Regex Email Match",
			field:        "email",
			op:           "regex",
			val:          `^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`,
			input:        map[string]interface{}{"email": "test.user@company.co"},
			expectInTrue: true,
		},
		{
			name:          "Regex Mismatch",
			field:         "email",
			op:            "regex",
			val:           `^\d+$`,
			input:         map[string]interface{}{"email": "not-a-number"},
			expectInFalse: true,
		},
		{
			name:         "Date Is Before",
			field:        "createdAt",
			op:           "isBefore",
			val:          "2026-12-31T00:00:00Z",
			input:        map[string]interface{}{"createdAt": "2026-05-15T10:00:00Z"},
			expectInTrue: true,
		},
		{
			name:         "Date Is After",
			field:        "expireDate",
			op:           "isAfter",
			val:          "2026-01-01",
			input:        map[string]interface{}{"expireDate": "2026-06-01"},
			expectInTrue: true,
		},
		{
			name:         "Array Contains Found",
			field:        "tags",
			op:           "arrayContains",
			val:          "vip",
			input:        map[string]interface{}{"tags": []interface{}{"free", "vip", "tester"}},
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

func TestIfCondition_MultiConditionsAndExpressions(t *testing.T) {
	nodeHandler := &IfConditionNode{}

	// Test OR combinator
	nodeConfigOR := &model.Node{
		ID:   "if_multi_or",
		Type: "deskmation.if",
		Parameters: map[string]interface{}{
			"combinator": "or",
			"conditions": []interface{}{
				map[string]interface{}{"field": "role", "operation": "equals", "value": "superadmin"},
				map[string]interface{}{"field": "score", "operation": "greaterThan", "value": "80"},
			},
		},
	}

	itemTrue := model.Item{JSON: map[string]interface{}{"role": "editor", "score": 95}}
	res, err := nodeHandler.Execute(context.Background(), nil, nodeConfigOR, []model.Item{itemTrue})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if len(res[0]) != 1 {
		t.Errorf("Expected item to match OR condition and go to True port")
	}

	// Test AND combinator
	nodeConfigAND := &model.Node{
		ID:   "if_multi_and",
		Type: "deskmation.if",
		Parameters: map[string]interface{}{
			"combinator": "and",
			"conditions": []interface{}{
				map[string]interface{}{"field": "role", "operation": "equals", "value": "editor"},
				map[string]interface{}{"field": "score", "operation": "greaterThan", "value": "90"},
			},
		},
	}
	res2, err := nodeHandler.Execute(context.Background(), nil, nodeConfigAND, []model.Item{itemTrue})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if len(res2[0]) != 1 {
		t.Errorf("Expected item to match AND condition and go to True port")
	}
}
