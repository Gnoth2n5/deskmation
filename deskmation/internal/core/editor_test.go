package core

import (
	"context"
	"testing"

	"deskmation/internal/model"
	"deskmation/internal/node"
)

type recordingNode struct {
	inputs map[string][]model.Item
}

func (n *recordingNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "test.recording", Category: "action", Outputs: []string{"main"}}
}

func (n *recordingNode) Execute(_ context.Context, _ *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	n.inputs[current.ID] = input
	if value, ok := current.Parameters["value"]; ok {
		return [][]model.Item{{{JSON: map[string]interface{}{"value": value}}}}, nil
	}
	return [][]model.Item{input}, nil
}

func editorWorkflow() *model.Workflow {
	return &model.Workflow{
		ID: "editor-test",
		Nodes: []model.Node{
			{ID: "start", Type: "test.recording", Parameters: map[string]interface{}{"value": "start"}},
			{ID: "short", Type: "test.recording", Parameters: map[string]interface{}{"value": "short"}},
			{ID: "long", Type: "test.recording"},
			{ID: "later", Type: "test.recording", Parameters: map[string]interface{}{"value": "later"}},
			{ID: "join", Type: "test.recording"},
		},
		Connections: model.Connections{
			"start": {"main": {{{Node: "short", Type: "main"}, {Node: "long", Type: "main"}}}},
			"short": {"main": {{{Node: "join", Type: "main"}}}},
			"long":  {"main": {{{Node: "later", Type: "main"}}}},
			"later": {"main": {{{Node: "join", Type: "main"}}}},
		},
	}
}

func TestEditorJoinWaitsForParents(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	result, err := NewEngine(node.DefaultRegistry()).Execute(context.Background(), editorWorkflow())
	if err != nil || result.Status != "success" {
		t.Fatalf("execution failed: %v, %+v", err, result)
	}
	input := probe.inputs["join"]
	if len(input) != 2 || input[0].JSON["value"] != "short" || input[1].JSON["value"] != "later" {
		t.Fatalf("join input must include both parents in node order: %+v", input)
	}
}

func TestEditorDisabledNodeForwardsInput(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	wf := editorWorkflow()
	wf.Nodes[2].Disabled = true
	_, err := NewEngine(node.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || len(probe.inputs["later"]) != 1 {
		t.Fatalf("disabled node did not forward input: %v, %+v", err, probe.inputs)
	}
}

func TestEditorRejectsCycle(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	wf := editorWorkflow()
	wf.Connections["join"] = map[string][][]model.ConnectionTarget{"main": {{{Node: "start", Type: "main"}}}}
	result, _ := NewEngine(node.DefaultRegistry()).Execute(context.Background(), wf)
	if result.Status != "error" || len(probe.inputs) != 0 {
		t.Fatalf("cycle must fail before executing nodes: %+v", result)
	}
}

func TestEditorRunsOnlySelectedNode(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	result, err := NewEngine(node.DefaultRegistry()).Run(context.Background(), editorWorkflow(), RunOptions{NodeID: "join", InputData: []model.Item{{JSON: map[string]interface{}{"value": "cached"}}}, Manual: true})
	if err != nil || len(probe.inputs) != 1 || len(result.NodeResults["join"].InputData) != 1 {
		t.Fatalf("step ran unrelated nodes: %+v, %v", result, err)
	}
}

func TestEditorPreparesAncestorsWithoutRunningTarget(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	result, err := NewEngine(node.DefaultRegistry()).Run(context.Background(), editorWorkflow(), RunOptions{NodeID: "join", PreviousOnly: true, Manual: true})
	if err != nil || len(probe.inputs) != 4 || len(result.NodeResults["join"].InputData) != 2 {
		t.Fatalf("ancestor preparation failed: %+v, %v", result, err)
	}
	if _, ran := probe.inputs["join"]; ran {
		t.Fatal("target must not run during preparation")
	}
}

func TestEditorPinsApplyOnlyToManualRuns(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	wf := editorWorkflow()
	wf.PinData = map[string][][]model.Item{"start": {{{JSON: map[string]interface{}{"value": "pinned"}}}}}
	engine := NewEngine(node.DefaultRegistry())
	manual, _ := engine.Run(context.Background(), wf, RunOptions{Manual: true})
	production, _ := engine.Run(context.Background(), wf, RunOptions{})
	if !manual.NodeResults["start"].Pinned || production.NodeResults["start"].Pinned {
		t.Fatal("pins must affect only manual execution")
	}
}

func TestEditorSnapshotsKeepIntegerPrecision(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	value := int64(9007199254740993)
	wf := editorWorkflow()
	wf.Nodes[0].Parameters["value"] = value
	result, err := NewEngine(node.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.NodeResults["short"].InputData[0].JSON["value"] != value {
		t.Fatalf("input precision changed: %+v, %v", result, err)
	}
}
