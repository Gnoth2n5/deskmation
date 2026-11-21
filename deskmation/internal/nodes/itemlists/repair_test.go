package itemlists

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestDescendingSortKeepsEqualOrder(t *testing.T) {
	input := []model.Item{{JSON: map[string]interface{}{"key": 1, "name": "first"}}, {JSON: map[string]interface{}{"key": 1, "name": "second"}}}
	output, err := (&ItemListsNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"operation": "sort", "sortField": "key", "sortOrder": "desc"}}, input)
	if err != nil || output[0][0].JSON["name"] != "first" {
		t.Fatalf("equal items changed order: %+v, %v", output, err)
	}
}
