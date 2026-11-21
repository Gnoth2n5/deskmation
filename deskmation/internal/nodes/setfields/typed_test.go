package setfields

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestTypedNestedAssignmentsKeepInput(t *testing.T) {
	input := []model.Item{{JSON: map[string]interface{}{"profile": map[string]interface{}{"name": "Original", "keep": true}}, Binary: map[string]model.BinaryData{"data": {FilePath: "source.txt"}}}}
	current := &model.Node{Parameters: map[string]interface{}{"assignments": []interface{}{map[string]interface{}{"name": "profile.name", "type": "string", "stringValue": "123"}}}}
	output, err := (&SetFieldsNode{}).Execute(context.Background(), nil, current, input)
	if err != nil {
		t.Fatal(err)
	}
	profile := output[0][0].JSON["profile"].(map[string]interface{})
	if profile["name"] != "123" || profile["keep"] != true || input[0].JSON["profile"].(map[string]interface{})["name"] != "Original" || output[0][0].Binary["data"].FilePath != "source.txt" {
		t.Fatal("assignment changed the input or removed sibling data")
	}
}
