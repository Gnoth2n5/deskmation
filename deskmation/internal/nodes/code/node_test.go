package code

import (
	"context"
	"testing"
	"time"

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

func TestCodeNode_EachItemMode(t *testing.T) {
	nodeHandler := &CodeNode{}

	nodeConfig := &model.Node{
		ID:   "code_each_item",
		Type: "deskmation.code",
		Parameters: map[string]interface{}{
			"mode": "eachItem",
			"jsCode": `
				return {
					index: $itemIndex,
					total: $json.price * $json.qty
				};
			`,
		},
	}

	inputs := []model.Item{
		{JSON: map[string]interface{}{"price": 10, "qty": 2}},
		{JSON: map[string]interface{}{"price": 5, "qty": 4}},
	}

	res, err := nodeHandler.Execute(context.Background(), nil, nodeConfig, inputs)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 2 {
		t.Fatalf("Expected 2 output items, got %+v", res)
	}

	if res[0][0].JSON["total"] != int64(20) && res[0][0].JSON["total"] != float64(20) {
		t.Errorf("Expected total 20, got %v", res[0][0].JSON["total"])
	}
	if res[0][1].JSON["total"] != int64(20) && res[0][1].JSON["total"] != float64(20) {
		t.Errorf("Expected total 20, got %v", res[0][1].JSON["total"])
	}
}

func TestCodeNode_NowHelper(t *testing.T) {
	nodeHandler := &CodeNode{}

	nodeConfig := &model.Node{
		ID:   "code_now",
		Type: "deskmation.code",
		Parameters: map[string]interface{}{
			"jsCode": `
				return [{
					json: {
						iso: $now.iso,
						year: $now.year,
						unix: $now.unix
					}
				}];
			`,
		},
	}

	res, err := nodeHandler.Execute(context.Background(), nil, nodeConfig, []model.Item{{JSON: map[string]interface{}{}}})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res[0]) != 1 {
		t.Fatalf("Expected 1 item, got %+v", res)
	}

	iso, _ := res[0][0].JSON["iso"].(string)
	if iso == "" {
		t.Errorf("Expected non-empty iso string")
	}

	year := res[0][0].JSON["year"]
	currentYear := time.Now().Year()
	if year != int64(currentYear) && year != currentYear {
		t.Errorf("Expected year %d, got %v", currentYear, year)
	}
}

func TestCodeNode_TimeoutInterrupt(t *testing.T) {
	nodeHandler := &CodeNode{}

	nodeConfig := &model.Node{
		ID:   "code_timeout",
		Type: "deskmation.code",
		Parameters: map[string]interface{}{
			"jsCode": `
				while(true) {}
			`,
		},
	}

	// Chạy với context timeout 50ms để kích hoạt interrupt ngay lập tức
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := nodeHandler.Execute(ctx, nil, nodeConfig, []model.Item{{JSON: map[string]interface{}{}}})
	if err == nil {
		t.Fatalf("Expected timeout error, but got nil")
	}
}
