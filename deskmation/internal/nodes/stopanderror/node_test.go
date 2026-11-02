package stopanderror

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestStopAndErrorNode_Execute(t *testing.T) {
	n := &StopAndErrorNode{}
	nodeDef := &model.Node{
		ID:   "stop_1",
		Type: "deskmation.stopAndError",
		Parameters: map[string]interface{}{
			"errorMessage": "Dừng khẩn cấp: User {{ $json.name }} bị chặn",
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"name": "Eve"}},
	}

	_, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err == nil {
		t.Fatalf("Expected error, got nil")
	}

	expected := "Dừng khẩn cấp: User Eve bị chặn"
	if err.Error() != expected {
		t.Errorf("Expected %q, got %q", expected, err.Error())
	}
}

