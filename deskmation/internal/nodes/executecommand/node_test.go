package executecommand

import (
	"context"
	"strings"
	"testing"

	"deskmation/internal/model"
)

func TestExecuteCommand_Basic(t *testing.T) {
	n := &ExecuteCommandNode{}
	nodeDef := &model.Node{
		ID:   "cmd_1",
		Type: "deskmation.executeCommand",
		Parameters: map[string]interface{}{
			"command": "echo 'deskmation_ok'",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 output item, got %+v", res)
	}

	out := res[0][0].JSON
	if out["exitCode"] != 0 {
		t.Errorf("Expected exitCode 0, got %v", out["exitCode"])
	}

	stdout, _ := out["stdout"].(string)
	if !strings.Contains(stdout, "deskmation_ok") {
		t.Errorf("Expected stdout to contain 'deskmation_ok', got %q", stdout)
	}
}

func TestExecuteCommand_Expression(t *testing.T) {
	n := &ExecuteCommandNode{}
	nodeDef := &model.Node{
		ID:   "cmd_expr",
		Type: "deskmation.executeCommand",
		Parameters: map[string]interface{}{
			"command": "echo 'val: {{ $json.val }}'",
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"val": "hello12345"}},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	stdout, _ := res[0][0].JSON["stdout"].(string)
	if !strings.Contains(stdout, "hello12345") {
		t.Errorf("Expected expression interpolation in stdout, got %q", stdout)
	}
}

func TestExecuteCommand_ContinueOnError(t *testing.T) {
	n := &ExecuteCommandNode{}

	// Case 1: fail without continueOnError
	failDef := &model.Node{
		ID:   "cmd_fail",
		Type: "deskmation.executeCommand",
		Parameters: map[string]interface{}{
			"command":         "exit 42",
			"continueOnError": false,
		},
	}
	_, err := n.Execute(context.Background(), nil, failDef, nil)
	if err == nil {
		t.Fatal("Expected error when exit 42 and continueOnError is false")
	}

	// Case 2: succeed with continueOnError
	continueDef := &model.Node{
		ID:   "cmd_continue",
		Type: "deskmation.executeCommand",
		Parameters: map[string]interface{}{
			"command":         "exit 42",
			"continueOnError": true,
		},
	}
	res, err := n.Execute(context.Background(), nil, continueDef, nil)
	if err != nil {
		t.Fatalf("Expected no error when continueOnError is true, got: %v", err)
	}
	if res[0][0].JSON["exitCode"] != 42 {
		t.Errorf("Expected exitCode 42, got %v", res[0][0].JSON["exitCode"])
	}
}

func TestExecuteCommand_MultiItemBatch(t *testing.T) {
	n := &ExecuteCommandNode{}
	nodeDef := &model.Node{
		ID:   "cmd_multi",
		Type: "deskmation.executeCommand",
		Parameters: map[string]interface{}{
			"shell":   "sh",
			"command": "echo 'id: {{ $json.id }}'",
		},
	}

	items := []model.Item{
		{JSON: map[string]interface{}{"id": "item1"}},
		{JSON: map[string]interface{}{"id": "item2"}},
		{JSON: map[string]interface{}{"id": "item3"}},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, items)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 3 {
		t.Fatalf("Expected 3 output items, got %d", len(res[0]))
	}

	for i, expectedID := range []string{"item1", "item2", "item3"} {
		stdout, _ := res[0][i].JSON["stdout"].(string)
		if !strings.Contains(stdout, expectedID) {
			t.Errorf("Expected output item %d to contain %s, got %s", i, expectedID, stdout)
		}
	}
}

