package merge

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestJoinsAndSqlInputs(t *testing.T) {
	execution := model.NewExecutionContext(nil)
	execution.SetNodeInputs("merge", map[int][]model.Item{0: {{JSON: map[string]interface{}{"id": 1}}, {JSON: map[string]interface{}{"id": 2}}}, 1: {{JSON: map[string]interface{}{"id": 2}}, {JSON: map[string]interface{}{"id": 3}}}, 2: {{JSON: map[string]interface{}{"id": 4}}}})
	for mode, want := range map[string]int{"inner": 1, "left": 2, "right": 2, "full": 3} {
		out, err := (&MergeNode{}).Execute(context.Background(), execution, &model.Node{ID: "merge", Parameters: map[string]interface{}{"mode": "fields", "joinMode": mode, "field1": "id", "field2": "id"}}, nil)
		if err != nil || len(out[0]) != want {
			t.Fatalf("Join %s: %v", mode, err)
		}
	}
	out, err := (&MergeNode{}).Execute(context.Background(), execution, &model.Node{ID: "merge", Parameters: map[string]interface{}{"mode": "append", "inputCount": 3}}, nil)
	if err != nil || len(out[0]) != 5 {
		t.Fatal("Merge did not append all inputs")
	}
	out, err = (&MergeNode{}).Execute(context.Background(), execution, &model.Node{ID: "merge", Parameters: map[string]interface{}{"mode": "sql", "inputCount": 3, "query": "SELECT a.id FROM input1 a INNER JOIN input2 b ON a.id=b.id UNION ALL SELECT id FROM input3"}}, nil)
	if err != nil || len(out[0]) != 2 {
		t.Fatalf("SQL: %v", err)
	}
}
