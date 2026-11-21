package core

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"fmt"
	"testing"
)

func TestSeparateErrorBranch(t *testing.T) {
	wf := &model.Workflow{ID: "errors", Nodes: []model.Node{{ID: "start", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [{json:{value:1}}];`}}, {ID: "fail", Type: "deskmation.code", OnError: "errorOutput", Parameters: map[string]interface{}{"jsCode": `throw new Error('Sample failure');`}}, {ID: "normal", Type: "deskmation.set"}, {ID: "recover", Type: "deskmation.set"}}, Connections: model.Connections{"start": {"main": {{{Node: "fail"}}}}, "fail": {"main": {{{Node: "normal"}}, {{Node: "recover"}}}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" {
		t.Fatalf("Branch: %v %s", err, result.Error)
	}
	if len(result.NodeResults["normal"].Data) > 0 || result.NodeResults["recover"].Status != "success" || len(result.NodeResults["fail"].Data) != 2 {
		t.Fatal("The error used the normal output")
	}
}
func TestResetLoopUsesReturnedData(t *testing.T) {
	wf := &model.Workflow{ID: "reset", Nodes: []model.Node{{ID: "source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [{json:{n:3}}];`}}, {ID: "loop", Type: "deskmation.loop", Parameters: map[string]interface{}{"reset": true, "maxIterations": 5}}, {ID: "body", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return $json.n > 0 ? {json:{n:$json.n-1}} : [];`}}, {ID: "done", Type: "deskmation.set"}}, Connections: model.Connections{"source": {"main": {{{Node: "loop"}}}}, "loop": {"main": {{{Node: "done"}}, {{Node: "body"}}}}, "body": {"main": {{{Node: "loop"}}}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" {
		t.Fatalf("Reset: %v %s", err, result.Error)
	}
	if result.NodeResults["body"].RunCount != 4 || len(result.OutputData) != 3 || fmt.Sprint(result.OutputData[2].JSON["n"]) != "0" {
		t.Fatal("Reset did not use the returned items")
	}
}
