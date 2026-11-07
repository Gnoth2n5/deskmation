package itemlists

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestSplitKeepsFieldsAndBinary(t *testing.T) {
	input := []model.Item{{JSON: map[string]interface{}{"keep": "value", "items": []interface{}{1, 2}}, Binary: map[string]model.BinaryData{"data": {FilePath: "source.txt"}}}}
	output, err := (&ItemListsNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"operation": "splitOutItems", "fieldToSplitOut": "items", "keepOtherFields": true}}, input)
	if err != nil || len(output[0]) != 2 || output[0][0].JSON["keep"] != "value" || output[0][0].Binary["data"].FilePath != "source.txt" {
		t.Fatalf("split lost data: %+v, %v", output, err)
	}
}

func TestDuplicateKeysKeepTheirTypes(t *testing.T) {
	input := []model.Item{{JSON: map[string]interface{}{"id": 1}}, {JSON: map[string]interface{}{"id": "1"}}}
	output, err := (&ItemListsNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"operation": "removeDuplicates", "compareField": "id"}}, input)
	if err != nil || len(output[0]) != 2 {
		t.Fatalf("different key types were merged: %+v, %v", output, err)
	}
}
