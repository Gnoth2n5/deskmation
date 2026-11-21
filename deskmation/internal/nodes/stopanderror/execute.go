package stopanderror

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// Execute trả về lỗi tùy biến để dừng workflow
func (n *StopAndErrorNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	if kind, _ := node.Parameters["errorType"].(string); kind == "object" {
		raw, _ := node.Parameters["errorObject"].(string)
		var item model.Item
		if len(inputItems) > 0 {
			item = inputItems[0]
		}
		raw, err := expr.EvaluateString(raw, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			return nil, fmt.Errorf("Error object must contain valid JSON")
		}
		message, _ := data["message"].(string)
		if message == "" {
			message = "Workflow stopped with an error"
		}
		return nil, &model.NodeErrorData{Message: message, Data: data}
	}
	rawMsg, _ := node.Parameters["errorMessage"].(string)
	if rawMsg == "" {
		rawMsg = "Workflow stopped with an error"
	}

	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	evalMsg, err := expr.EvaluateString(rawMsg, currentItem, inputItems, execCtx)
	if err == nil && strings.TrimSpace(evalMsg) != "" {
		rawMsg = evalMsg
	}

	return nil, errors.New(rawMsg)
}
