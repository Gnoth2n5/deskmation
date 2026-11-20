package core

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func batchWorkflow() *model.Workflow {
	return &model.Workflow{ID: "batch", Nodes: []model.Node{
		{ID: "source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": "return [1,2,3].map(value => ({json:{value}}));"}},
		{ID: "loop", Type: "deskmation.loop", Parameters: map[string]interface{}{"batchSize": 2}},
		{ID: "body", Type: "deskmation.set", Parameters: map[string]interface{}{"assignments": []interface{}{map[string]interface{}{"name": "value", "type": "number", "numberValue": "{{ $json.value * 2 }}"}}}},
		{ID: "done", Type: "deskmation.set"},
	}, Connections: model.Connections{"source": {"main": {{{Node: "loop", Type: "main"}}}}, "loop": {"main": {{{Node: "done", Type: "main"}}, {{Node: "body", Type: "main"}}}}, "body": {"main": {{{Node: "loop", Type: "main"}}}}}}
}

func TestLoopBatchesAndCollectsBodyOutput(t *testing.T) {
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), batchWorkflow())
	if err != nil || result.Status != "success" {
		t.Fatalf("Loop failed: %+v, %v", result, err)
	}
	if result.NodeResults["body"].RunCount != 2 || len(result.OutputData) != 3 {
		t.Fatalf("Unexpected batch result: %+v", result)
	}
	for i, item := range result.OutputData {
		if fmt.Sprint(item.JSON["value"]) != fmt.Sprint((i+1)*2) {
			t.Fatalf("Unexpected output: %+v", result.OutputData)
		}
	}
	if len(result.NodeResults["body"].InputData) != 3 {
		t.Fatal("History must keep all processed input items")
	}
}

func TestLoopChecksLimitsBeforeBodyActions(t *testing.T) {
	wf := batchWorkflow()
	wf.Nodes[1].Parameters = map[string]interface{}{"batchSize": 1, "maxIterations": 2}
	result, _ := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if result.Status != "error" || !strings.Contains(result.Error, "iterations") {
		t.Fatalf("Expected the iteration limit: %+v", result)
	}
	if _, exists := result.NodeResults["body"]; exists {
		t.Fatal("The body must not run past its limit")
	}
}

func TestNestedLoops(t *testing.T) {
	wf := batchWorkflow()
	wf.Nodes[1].Parameters["batchSize"] = 1
	wf.Nodes = append(wf.Nodes, model.Node{ID: "inner", Type: "deskmation.loop", Parameters: map[string]interface{}{"batchSize": 1}})
	wf.Connections["loop"]["main"][1] = []model.ConnectionTarget{{Node: "inner", Type: "main"}}
	wf.Connections["inner"] = map[string][][]model.ConnectionTarget{"main": {{{Node: "loop", Type: "main"}}, {{Node: "body", Type: "main"}}}}
	wf.Connections["body"]["main"][0] = []model.ConnectionTarget{{Node: "inner", Type: "main"}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" || len(result.OutputData) != 3 || result.NodeResults["body"].RunCount != 3 {
		t.Fatalf("Nested loop failed: %+v, %v", result, err)
	}
}

func TestLoopCancellation(t *testing.T) {
	wf := batchWorkflow()
	wf.Nodes[2] = model.Node{ID: "body", Type: "deskmation.wait", Parameters: map[string]interface{}{"amount": 0.2, "unit": "seconds"}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { time.Sleep(20 * time.Millisecond); cancel() }()
	result, _ := NewEngine(nodes.DefaultRegistry()).Execute(ctx, wf)
	if result.Status != "cancelled" {
		t.Fatalf("Loop must stop when cancelled: %+v", result)
	}
}

func TestLoopRejectsInvalidReturnAndPartialPreparation(t *testing.T) {
	engine := NewEngine(nodes.DefaultRegistry())
	wf := batchWorkflow()
	wf.Connections["body"]["main"][0][0].Node = "source"
	result, err := engine.Execute(context.Background(), wf)
	if err == nil || result.Status != "error" || len(result.NodeResults) != 0 {
		t.Fatal("Invalid loop connections must fail before an action")
	}
	result, err = engine.Run(context.Background(), batchWorkflow(), RunOptions{NodeID: "body", PreviousOnly: true})
	if err == nil || len(result.NodeResults) != 0 {
		t.Fatal("Partial preparation must not execute a loop body")
	}
}

type workflowMemory struct {
	workflows  map[string]*model.Workflow
	executions []*model.ExecutionResult
}

func (s *workflowMemory) GetWorkflow(id string) (*model.Workflow, error) {
	wf := s.workflows[id]
	if wf == nil {
		return nil, fmt.Errorf("Workflow does not exist")
	}
	return wf, nil
}
func (s *workflowMemory) SaveExecution(result *model.ExecutionResult) error {
	s.executions = append(s.executions, result)
	return nil
}

func TestWorkflowCallsKeepInputOutputAndHistory(t *testing.T) {
	child := &model.Workflow{ID: "child", Nodes: []model.Node{{ID: "input", Type: "deskmation.workflowInputTrigger"}, {ID: "set", Type: "deskmation.set", Parameters: map[string]interface{}{"fields": "{\"child\":true}"}}}, Connections: model.Connections{"input": {"main": {{{Node: "set", Type: "main"}}}}}}
	store := &workflowMemory{workflows: map[string]*model.Workflow{"child": child}}
	engine := NewEngine(nodes.DefaultRegistry())
	engine.SetWorkflowStore(store)
	parent := &model.Workflow{ID: "parent", Nodes: []model.Node{{ID: "call", Type: "deskmation.executeWorkflow", Parameters: map[string]interface{}{"workflowId": "child"}}}}
	result, err := engine.Run(context.Background(), parent, RunOptions{NodeID: "call", InputData: []model.Item{{JSON: map[string]interface{}{"value": 7}}}, Manual: true})
	if err != nil || result.Status != "success" || len(result.OutputData) != 1 || result.OutputData[0].JSON["child"] != true || result.OutputData[0].JSON["value"] != 7 {
		t.Fatalf("Child workflow failed: %+v, %v", result, err)
	}
	if len(store.executions) != 1 || store.executions[0].ParentExecutionID != result.ExecutionID || result.NodeResults["call"].SubExecutionID != store.executions[0].ExecutionID {
		t.Fatal("Link child execution history to its parent")
	}
	child.Nodes[1] = model.Node{ID: "set", Type: "deskmation.executeWorkflow", Parameters: map[string]interface{}{"workflowId": "child"}}
	result, _ = engine.Run(context.Background(), parent, RunOptions{NodeID: "call", InputData: []model.Item{{JSON: map[string]interface{}{}}}})
	if result.Status != "error" || !strings.Contains(result.Error, "repeats") {
		t.Fatalf("Repeated workflow calls must stop: %+v", result)
	}
}

func TestLoopCanContinueWithErrorData(t *testing.T) {
	wf := batchWorkflow()
	wf.Nodes[1].OnError = "continue"
	wf.Nodes[2] = model.Node{ID: "body", Type: "deskmation.stopAndError", Parameters: map[string]interface{}{"errorMessage": "Sample failure"}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" || len(result.OutputData) != 1 || result.OutputData[0].JSON["error"] == nil {
		t.Fatalf("Continue must pass the loop error to done: %+v, %v", result, err)
	}
}
