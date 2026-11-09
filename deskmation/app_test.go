package main

import (
	"context"
	"testing"

	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

func TestStepRejectsChangedUpstreamInput(t *testing.T) {
	a := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
	wf := &model.Workflow{ID: "test", Nodes: []model.Node{
		{ID: "a", Type: "deskmation.set", Parameters: map[string]interface{}{"mode": "manual", "fields": map[string]interface{}{"value": "original"}}},
		{ID: "b", Type: "deskmation.set", Parameters: map[string]interface{}{}},
	}, Connections: model.Connections{"a": {"main": {{{Node: "b", Type: "main"}}}}}}
	first, err := a.RunWorkflow(wf)
	if err != nil || first.Status != "success" {
		t.Fatalf("initial execution failed: %+v, %v", first, err)
	}
	wf.Nodes[0].Parameters["fields"] = map[string]interface{}{"value": "changed"}
	_, err = a.RunNode(model.NodeExecutionRequest{Workflow: wf, NodeID: "b", SourceExecutionID: first.ExecutionID})
	if err == nil {
		t.Fatal("step must reject input from a different upstream configuration")
	}
}

func TestStepReturnsOnlyNewResults(t *testing.T) {
	a := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
	wf := &model.Workflow{ID: "test", Nodes: []model.Node{{ID: "a", Type: "deskmation.manualTrigger"}, {ID: "b", Type: "deskmation.set"}}, Connections: model.Connections{"a": {"main": {{{Node: "b", Type: "main"}}}}}}
	first, err := a.RunWorkflow(wf)
	if err != nil {
		t.Fatal(err)
	}
	result, err := a.RunNode(model.NodeExecutionRequest{Workflow: wf, NodeID: "b", SourceExecutionID: first.ExecutionID})
	if err != nil || len(result.NodeResults) != 1 {
		t.Fatalf("step must return only refreshed data: %+v, %v", result, err)
	}
	if len(a.lastExecution.NodeResults) != 2 {
		t.Fatal("server must keep upstream data for later steps")
	}
}

func TestExecutionKeepsPartialResultsOnCancellation(t *testing.T) {
	a := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, _ := a.engine.Run(ctx, &model.Workflow{ID: "test", Nodes: []model.Node{{ID: "a", Type: "deskmation.manualTrigger"}}}, core.RunOptions{Manual: true})
	if result.Status != "cancelled" {
		t.Fatalf("incorrect status: %+v", result)
	}
}
