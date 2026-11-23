package core

import (
	"context"
	"testing"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

func TestMergeChecksPortsBeforeExecutingParents(t *testing.T) {
	for _, mode := range []string{"fields", "position", "append"} {
		workflow := &model.Workflow{Nodes: []model.Node{
			{ID: "source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": "throw new Error('Parent must stay inactive');"}},
			{ID: "merge", Type: "deskmation.merge", Parameters: map[string]interface{}{"mode": mode, "inputCount": 2}},
		}, Connections: model.Connections{"source": {"main": {{{Node: "merge", Index: 2}}}}}}
		result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), workflow)
		if err == nil || len(result.NodeResults) != 0 {
			t.Fatalf("%s must reject an unused input before actions", mode)
		}
	}
}

func TestAppendIgnoresSavedJoinExpressions(t *testing.T) {
	workflow := &model.Workflow{Nodes: []model.Node{{ID: "merge", Type: "deskmation.merge", Parameters: map[string]interface{}{"mode": "append", "includeUnmatched": "{{ missingValue() }}"}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), workflow)
	if err != nil || result.Status != "success" {
		t.Fatalf("Append must ignore join settings: %+v, %v", result, err)
	}
}
