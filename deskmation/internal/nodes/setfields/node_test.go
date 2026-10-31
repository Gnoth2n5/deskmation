package setfields

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestSetFieldsNode_BuilderAndExpressions(t *testing.T) {
	n := &SetFieldsNode{}

	nodeConfig := &model.Node{
		ID:   "set_test",
		Type: "deskmation.set",
		Parameters: map[string]interface{}{
			"mode": "append",
			"fieldsList": []interface{}{
				map[string]interface{}{"name": "greeting", "value": "Hello {{ $json.name }}"},
				map[string]interface{}{"name": "age", "value": "30"},
				map[string]interface{}{"name": "isActive", "value": "true"},
			},
		},
	}

	input := []model.Item{
		{
			JSON: map[string]interface{}{
				"name": "Alice",
				"old":  "keepMe",
			},
			Binary: map[string]model.BinaryData{
				"data": {FileName: "test.pdf"},
			},
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeConfig, input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 output item, got %+v", res)
	}

	outItem := res[0][0]
	if outItem.JSON["greeting"] != "Hello Alice" {
		t.Errorf("Expected greeting 'Hello Alice', got '%v'", outItem.JSON["greeting"])
	}
	if outItem.JSON["age"] != float64(30) && outItem.JSON["age"] != int64(30) {
		t.Errorf("Expected age 30, got '%v' (%T)", outItem.JSON["age"], outItem.JSON["age"])
	}
	if outItem.JSON["isActive"] != true {
		t.Errorf("Expected isActive true (bool), got '%v' (%T)", outItem.JSON["isActive"], outItem.JSON["isActive"])
	}
	if outItem.JSON["old"] != "keepMe" {
		t.Errorf("Expected old field to be preserved in append mode")
	}
	if outItem.Binary["data"].FileName != "test.pdf" {
		t.Errorf("Expected binary data to be preserved")
	}
}

func TestSetFieldsNode_ReplaceMode(t *testing.T) {
	n := &SetFieldsNode{}

	nodeConfig := &model.Node{
		ID:   "set_replace",
		Type: "deskmation.set",
		Parameters: map[string]interface{}{
			"mode": "replace",
			"fieldsList": []interface{}{
				map[string]interface{}{"name": "fresh", "value": "data"},
			},
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"old": "removeMe"}},
	}

	res, err := n.Execute(context.Background(), nil, nodeConfig, input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	outJSON := res[0][0].JSON
	if _, exists := outJSON["old"]; exists {
		t.Errorf("Old fields should be removed in replace mode")
	}
	if outJSON["fresh"] != "data" {
		t.Errorf("Expected fresh data")
	}
}
