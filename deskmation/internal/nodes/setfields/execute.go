package setfields

import (
	"context"
	"encoding/json"
	"fmt"

	"deskmation/internal/model"
)

// Execute gán các trường mới vào từng item trong danh sách
func (n *SetFieldsNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	mode, _ := node.Parameters["mode"].(string)
	fieldsRaw, _ := node.Parameters["fields"].(string)

	var newFields map[string]interface{}
	if fieldsRaw != "" {
		if err := json.Unmarshal([]byte(fieldsRaw), &newFields); err != nil {
			return nil, fmt.Errorf("tham số 'fields' phải là một JSON Object hợp lệ: %w", err)
		}
	} else {
		newFields = make(map[string]interface{})
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		var merged map[string]interface{}
		if mode == "replace" {
			merged = make(map[string]interface{})
		} else {
			merged = make(map[string]interface{})
			for k, v := range item.JSON {
				merged[k] = v
			}
		}

		for k, v := range newFields {
			merged[k] = v
		}

		outputItems = append(outputItems, model.Item{JSON: merged})
	}

	return [][]model.Item{outputItems}, nil
}
