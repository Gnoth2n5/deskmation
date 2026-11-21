package execution

import (
	"deskmation/internal/model"
	"fmt"
	"testing"
)

func TestRetrySelectsOriginalOrCurrentWorkflow(t *testing.T) {
	store, service := executionStore(t)
	wf := &model.Workflow{ID: "retry", Nodes: []model.Node{{ID: "source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [{json:{value:1}}];`}}}}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	original, err := service.RunWorkflow(wf)
	if err != nil {
		t.Fatal(err)
	}
	wf.Nodes[0].Parameters["jsCode"] = `return [{json:{value:2}}];`
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	for _, current := range []bool{false, true} {
		retry, err := service.RetryExecution(original.ExecutionID, current, "request")
		if err != nil {
			t.Fatal(err)
		}
		want := "1"
		if current {
			want = "2"
		}
		if fmt.Sprint(retry.NodeResults["source"].Data[0][0].JSON["value"]) != want || retry.RetryOf != original.ExecutionID {
			t.Fatal("Retry used another workflow version")
		}
	}
	loaded, err := service.LoadExecution(original.ExecutionID)
	if err != nil || loaded.Workflow == nil {
		t.Fatal("Execution snapshot could not be loaded")
	}
	step, err := service.RunNode(model.NodeExecutionRequest{Workflow: loaded.Workflow, NodeID: "source", SourceExecutionID: loaded.ExecutionID})
	if err != nil || step.Status != "success" {
		t.Fatalf("Loaded execution could not prepare a step: %v", err)
	}
}

func TestRetryStepKeepsCapturedInput(t *testing.T) {
	_, service := executionStore(t)
	wf := &model.Workflow{ID: "step", Nodes: []model.Node{{ID: "code", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$json.value}};`}}}}
	initial, err := service.RunNode(model.NodeExecutionRequest{Workflow: wf, NodeID: "code", InputData: []model.Item{{JSON: map[string]interface{}{"value": 41}}}})
	if err != nil {
		t.Fatal(err)
	}
	retried, err := service.RetryExecution(initial.ExecutionID, false, "retry")
	if err != nil || retried.Status != "success" || fmt.Sprint(retried.NodeResults["code"].Data[0][0].JSON["value"]) != "41" {
		t.Fatalf("The step lost its captured input: %v", err)
	}
}
