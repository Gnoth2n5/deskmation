package filter

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestFilterNode_Execute(t *testing.T) {
	n := &FilterNode{}
	nodeDef := &model.Node{
		ID:   "filter_1",
		Type: "deskmation.filter",
		Parameters: map[string]interface{}{
			"field":     "age",
			"operation": "greaterThan",
			"value":     "18",
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"name": "Alice", "age": 25}},
		{JSON: map[string]interface{}{"name": "Bob", "age": 15}},
		{JSON: map[string]interface{}{"name": "Charlie", "age": 30}},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("Filter failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 2 {
		t.Fatalf("Expected 2 filtered items, got %d", len(res[0]))
	}

	if res[0][0].JSON["name"] != "Alice" || res[0][1].JSON["name"] != "Charlie" {
		t.Errorf("Unexpected filtered items: %+v", res[0])
	}
}

