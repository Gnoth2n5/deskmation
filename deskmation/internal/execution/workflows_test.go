package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"fmt"
	"strings"
	"testing"
)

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
	engine := core.NewEngine(nodes.DefaultRegistry())
	NewService(engine, store)
	parent := &model.Workflow{ID: "parent", Nodes: []model.Node{{ID: "call", Type: "deskmation.executeWorkflow", Parameters: map[string]interface{}{"workflowId": "child"}}}}
	result, err := engine.Run(context.Background(), parent, core.RunOptions{NodeID: "call", InputData: []model.Item{{JSON: map[string]interface{}{"value": 7}}}, Manual: true})
	if err != nil || result.Status != "success" || len(result.OutputData) != 1 || result.OutputData[0].JSON["child"] != true || result.OutputData[0].JSON["value"] != 7 {
		t.Fatalf("Child workflow failed: %+v, %v", result, err)
	}
	if len(store.executions) != 1 || store.executions[0].ParentExecutionID != result.ExecutionID || result.NodeResults["call"].SubExecutionID != store.executions[0].ExecutionID {
		t.Fatal("Link child execution history to its parent")
	}
	child.Nodes[1] = model.Node{ID: "set", Type: "deskmation.executeWorkflow", Parameters: map[string]interface{}{"workflowId": "child"}}
	result, _ = engine.Run(context.Background(), parent, core.RunOptions{NodeID: "call", InputData: []model.Item{{JSON: map[string]interface{}{}}}})
	if result.Status != "error" || !strings.Contains(result.Error, "repeats") {
		t.Fatalf("Repeated workflow calls must stop: %+v", result)
	}
}
