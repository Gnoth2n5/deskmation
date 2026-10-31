package nodes

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestCodeNodeExecution(t *testing.T) {
	nodeHandler := &CodeNode{}

	input := []model.Item{
		{JSON: map[string]interface{}{"num": 10, "name": "n8n"}},
		{JSON: map[string]interface{}{"num": 20, "name": "deskmation"}},
	}

	execNode := &model.Node{
		ID:   "code_1",
		Type: "deskmation.code",
		Parameters: map[string]interface{}{
			"jsCode": `
				const items = $input.all();
				return items.map(it => ({
					json: {
						doubled: it.json.num * 2,
						upperName: it.json.name.toUpperCase()
					}
				}));
			`,
		},
	}

	res, err := nodeHandler.Execute(context.Background(), nil, execNode, input)
	if err != nil {
		t.Fatalf("CodeNode execution failed: %v", err)
	}

	if len(res) == 0 || len(res[0]) != 2 {
		t.Fatalf("Expected 2 output items, got %d", len(res[0]))
	}

	first := res[0][0].JSON
	if first["doubled"] != int64(20) && first["doubled"] != 20 {
		t.Errorf("Expected doubled=20, got %v", first["doubled"])
	}
	if first["upperName"] != "N8N" {
		t.Errorf("Expected upperName='N8N', got %v", first["upperName"])
	}
}
