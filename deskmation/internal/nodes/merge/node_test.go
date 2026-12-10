package merge

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestMergeModes(t *testing.T) {
	execution := model.NewExecutionContext(&model.Workflow{})
	execution.SetNodeInputs("merge", map[int][]model.Item{0: {{JSON: map[string]interface{}{"id": 1, "left": true}}, {JSON: map[string]interface{}{"id": 2}}}, 1: {{JSON: map[string]interface{}{"id": 1, "right": true}}, {JSON: map[string]interface{}{"id": 3}}}})
	for _, test := range []struct {
		mode  string
		keep  bool
		count int
	}{{"append", false, 4}, {"fields", false, 1}, {"fields", true, 3}, {"position", false, 2}} {
		result, err := (&MergeNode{}).Execute(context.Background(), execution, &model.Node{ID: "merge", Parameters: map[string]interface{}{"mode": test.mode, "field1": "id", "field2": "id", "includeUnmatched": test.keep}}, nil)
		if err != nil || len(result[0]) != test.count {
			t.Fatalf("Unexpected merge result for %s: %+v, %v", test.mode, result, err)
		}
		if test.mode == "fields" && result[0][0].JSON["right"] != true {
			t.Fatal("Merge must join the matching items")
		}
	}
}

func TestJoinReportsAdditionalInputData(t *testing.T) {
	execution := model.NewExecutionContext(&model.Workflow{})
	execution.SetNodeInputs("merge", map[int][]model.Item{2: {{JSON: map[string]interface{}{"value": "keep"}}}})
	current := &model.Node{ID: "merge", Parameters: map[string]interface{}{"mode": "fields", "inputCount": 3}}
	if _, err := (&MergeNode{}).Execute(context.Background(), execution, current, nil); err == nil {
		t.Fatal("A join must not discard additional input data")
	}
}
