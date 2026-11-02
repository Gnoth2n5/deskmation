package localfiletrigger

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestLocalFileTriggerNode_Descriptor(t *testing.T) {
	n := &LocalFileTriggerNode{}
	desc := n.Descriptor()
	if desc.Type != "deskmation.localFileTrigger" {
		t.Fatalf("Unexpected type: %s", desc.Type)
	}
	if desc.Category != "trigger" {
		t.Fatalf("Expected category trigger, got %s", desc.Category)
	}
}

func TestLocalFileTriggerNode_Execute(t *testing.T) {
	n := &LocalFileTriggerNode{}
	nodeDef := &model.Node{
		ID:   "file_trigger_1",
		Type: "deskmation.localFileTrigger",
		Parameters: map[string]interface{}{
			"folderPath": "/tmp/testdir",
		},
	}

	// 1. Without trigger data (manual test)
	res, err := n.Execute(context.Background(), nil, nodeDef, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 output item, got %+v", res)
	}
	if res[0][0].JSON["event"] != "manual_test" {
		t.Errorf("Expected manual_test, got %v", res[0][0].JSON["event"])
	}

	// 2. With trigger data
	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.TriggerData = []model.Item{
		{
			JSON: map[string]interface{}{
				"event":    "create",
				"filePath": "/tmp/testdir/new_file.txt",
			},
		},
	}
	res2, err := n.Execute(context.Background(), execCtx, nodeDef, nil)
	if err != nil {
		t.Fatalf("Execute with triggerData failed: %v", err)
	}
	if res2[0][0].JSON["event"] != "create" {
		t.Errorf("Expected event create, got %v", res2[0][0].JSON["event"])
	}
}

