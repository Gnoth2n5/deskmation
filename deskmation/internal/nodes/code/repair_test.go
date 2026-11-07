package code

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestReorderedItemsKeepTheirBinary(t *testing.T) {
	input := []model.Item{{JSON: map[string]interface{}{"id": "one"}, Binary: map[string]model.BinaryData{"data": {FilePath: "one.txt"}}}, {JSON: map[string]interface{}{"id": "two"}, Binary: map[string]model.BinaryData{"data": {FilePath: "two.txt"}}}}
	output, err := (&CodeNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"jsCode": "return $input.all().reverse();"}}, input)
	if err != nil || output[0][0].Binary["data"].FilePath != "two.txt" {
		t.Fatalf("wrong binary identity: %+v, %v", output, err)
	}
}
