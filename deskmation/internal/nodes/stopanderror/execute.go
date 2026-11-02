package stopanderror

import (
	"context"
	"fmt"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// Execute trả về lỗi tùy biến để dừng workflow
func (n *StopAndErrorNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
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

	return nil, fmt.Errorf("%s", rawMsg)
}

