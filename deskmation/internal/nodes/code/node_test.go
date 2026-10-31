package code

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestCodeNode_TransformAndLogs(t *testing.T) {
	nodeHandler := &CodeNode{}

	nodeConfig := &model.Node{
		ID:   "code_test_node",
		Type: "deskmation.code",
		Parameters: map[string]interface{}{
			"jsCode": `
				console.log("Starting calculation...");
				const items = $input.all();
				console.log("Received item count:", items.length);
				return items.map(it => ({
					originalId: it.json.id,
					doubled: it.json.id * 2
				}));
			`,
		},
	}

	execCtx := model.NewExecutionContext(&model.Workflow{})
	inputs := []model.Item{
		{JSON: map[string]interface{}{"id": 10}},
		{JSON: map[string]interface{}{"id": 25}},
	}

	res, err := nodeHandler.Execute(context.Background(), execCtx, nodeConfig, inputs)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 2 {
		t.Fatalf("Expected 2 output items, got %+v", res)
	}

	firstDoubled := res[0][0].JSON["doubled"]
	if firstDoubled != int64(20) && firstDoubled != float64(20) {
		t.Errorf("Expected first doubled 20, got %v", firstDoubled)
	}

	// Verify logs
	logs := execCtx.GetNodeLogs("code_test_node")
	if len(logs) != 2 {
		t.Fatalf("Expected 2 logs, got %d: %+v", len(logs), logs)
	}

	if logs[0] != "Starting calculation..." {
		t.Errorf("Expected first log 'Starting calculation...', got '%s'", logs[0])
	}
	if logs[1] != "Received item count: 2" {
		t.Errorf("Expected second log 'Received item count: 2', got '%s'", logs[1])
	}
}
