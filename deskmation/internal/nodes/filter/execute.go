package filter

import (
	"context"

	"deskmation/internal/model"
	"deskmation/internal/nodes/ifcondition"
)

// Execute lọc các item theo điều kiện và trả về các item thỏa mãn
func (n *FilterNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	combinator, _ := node.Parameters["combinator"].(string)
	if combinator != "or" {
		combinator = "and"
	}

	rules := ifcondition.ExtractRules(node.Parameters)

	var matchedItems []model.Item
	for _, item := range inputItems {
		matched, err := ifcondition.EvaluateRules(item, inputItems, execCtx, rules, combinator)
		if err != nil {
			return nil, err
		}
		if matched {
			matchedItems = append(matchedItems, item)
		}
	}

	return [][]model.Item{matchedItems}, nil
}
