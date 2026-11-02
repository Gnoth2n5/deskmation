package switchnode

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"deskmation/internal/model"
)

func TestSwitchNode_Execute(t *testing.T) {
	n := &SwitchNode{}
	nodeDef := &model.Node{
		ID:   "switch_1",
		Type: "deskmation.switch",
		Parameters: map[string]interface{}{
			"rules": []interface{}{
				map[string]interface{}{
					"output":    0,
					"field":     "type",
					"operation": "equals",
					"value":     "vip",
				},
				map[string]interface{}{
					"output":    1,
					"field":     "type",
					"operation": "equals",
					"value":     "regular",
				},
			},
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"id": 1, "type": "vip"}},
		{JSON: map[string]interface{}{"id": 2, "type": "regular"}},
		{JSON: map[string]interface{}{"id": 3, "type": "guest"}},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("Switch failed: %v", err)
	}

	if len(res) != 5 {
		t.Fatalf("Expected 5 outputs, got %d", len(res))
	}

	// Output 0: VIP (id: 1)
	if len(res[0]) != 1 || res[0][0].JSON["id"] != 1 {
		t.Errorf("Expected item 1 in output 0, got %+v", res[0])
	}

	// Output 1: Regular (id: 2)
	if len(res[1]) != 1 || res[1][0].JSON["id"] != 2 {
		t.Errorf("Expected item 2 in output 1, got %+v", res[1])
	}

	// Output 2: empty
	if len(res[2]) != 0 {
		t.Errorf("Expected output 2 to be empty, got %+v", res[2])
	}

	// Output 4: Fallback (id: 3, guest)
	if len(res[4]) != 1 || res[4][0].JSON["id"] != 3 {
		t.Errorf("Expected item 3 in fallback output 4, got %+v", res[4])
	}

	// Verify serialization: ensure empty outputs serialize as [] not null
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}
	if string(b) == "" || strings.Contains(string(b), "null") {
		t.Errorf("Expected empty slices to serialize as [] without null, got: %s", string(b))
	}
}

