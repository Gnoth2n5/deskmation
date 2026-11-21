package core

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"encoding/json"
	"fmt"
	"testing"
)

func roundTripExecution(t *testing.T, result *model.ExecutionResult) *model.ExecutionResult {
	t.Helper()
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var copy model.ExecutionResult
	if err := json.Unmarshal(data, &copy); err != nil {
		t.Fatal(err)
	}
	return &copy
}

func TestDurableWaitResumesWithoutRepeatingNodes(t *testing.T) {
	wf := &model.Workflow{ID: "pause", Nodes: []model.Node{
		{ID: "source", Name: "Source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [{json:{value:7}}];`}},
		{ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"amount": 1, "unit": "minutes"}},
		{ID: "done", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$('Source').item.json.value}};`}},
	}, Connections: model.Connections{"source": {"main": {{{Node: "wait"}}}}, "wait": {"main": {{{Node: "done"}}}}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine := NewEngine(nodes.DefaultRegistry())
	result, err := engine.Run(ctx, wf, RunOptions{Manual: true, Durable: true, ResumeBaseURL: "http://localhost:5679"})
	if err != nil || result.Status != "waiting" || result.Checkpoint == nil {
		t.Fatalf("Pause status %s, error %v", result.Status, err)
	}
	if !result.FinishedAt.IsZero() {
		t.Fatal("A waiting execution has no finish time")
	}
	if _, exists := result.NodeResults["done"]; exists {
		t.Fatal("A downstream node ran before resume")
	}
	resumed, err := NewEngine(nodes.DefaultRegistry()).Run(context.Background(), result.Workflow, RunOptions{Resume: roundTripExecution(t, result)})
	if err != nil || resumed.Status != "success" || resumed.ExecutionID != result.ExecutionID {
		t.Fatalf("Resume status %s, error %v", resumed.Status, err)
	}
	if resumed.NodeResults["source"].RunCount != 1 || len(resumed.RunOutputs["source"]) != 1 || fmt.Sprint(resumed.OutputData[0].JSON["value"]) != "7" {
		t.Fatal("Resume repeated a node or lost linked data")
	}
}

func TestDurableWaitInsideLoopKeepsCompletedBatches(t *testing.T) {
	wf := batchWorkflow()
	wf.Nodes[0].Name = "Source"
	wf.Nodes[1].Parameters["batchSize"] = 1
	wf.Nodes = append(wf.Nodes, model.Node{ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"mode": "webhook"}})
	wf.Connections["loop"]["main"][1] = []model.ConnectionTarget{{Node: "wait"}}
	wf.Connections["wait"] = map[string][][]model.ConnectionTarget{"main": {{{Node: "body"}}}}
	wf.Nodes[2] = model.Node{ID: "body", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$('Source').item.json.value}};`}}
	result, err := NewEngine(nodes.DefaultRegistry()).Run(context.Background(), wf, RunOptions{Durable: true, Manual: true})
	for i := 0; i < 3; i++ {
		if err != nil || result.Status != "waiting" {
			t.Fatalf("Batch %d pause: %s %v", i, result.Status, err)
		}
		result, err = NewEngine(nodes.DefaultRegistry()).Run(context.Background(), wf, RunOptions{Resume: roundTripExecution(t, result), ResumeData: []model.Item{{JSON: map[string]interface{}{"accepted": true}}}})
	}
	if err != nil || result.Status != "success" || len(result.OutputData) != 3 {
		t.Fatalf("Loop completion: %s %v", result.Status, err)
	}
	if result.NodeResults["source"].RunCount != 1 || result.NodeResults["body"].RunCount != 3 || result.NodeResults["wait"].RunCount != 3 {
		t.Fatal("Resume repeated completed batches")
	}
	for i, item := range result.OutputData {
		if fmt.Sprint(item.JSON["value"]) != fmt.Sprint(i+1) {
			t.Fatalf("Batch %d lost its linked source", i)
		}
	}
}
