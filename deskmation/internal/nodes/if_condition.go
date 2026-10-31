package nodes

import (
	"context"
	"fmt"
	"strings"

	"deskmation/internal/model"
)

type IfConditionNode struct{}

func init() {
	DefaultRegistry().Register(&IfConditionNode{})
}

func (n *IfConditionNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.if",
		Name:        "If Condition",
		Category:    "logic",
		Description: "Rẽ nhánh quy trình theo 2 cổng True hoặc False dựa trên điều kiện",
		Icon:        "git-branch",
		Outputs:     []string{"true", "false"},
	}
}

func (n *IfConditionNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	returnDataTrue := make([]model.Item, 0)
	returnDataFalse := make([]model.Item, 0)

	fieldKey, _ := node.Parameters["field"].(string)
	operation, _ := node.Parameters["operation"].(string)
	compareValue, _ := node.Parameters["value"].(string)

	if operation == "" {
		operation = "equals"
	}

	for _, item := range inputItems {
		var actualVal interface{}
		if fieldKey != "" && item.JSON != nil {
			actualVal = item.JSON[fieldKey]
		} else if item.JSON != nil {
			// Nếu không chỉ định field, kiểm tra xem có field nào true/thành công không
			if sc, ok := item.JSON["statusCode"]; ok {
				actualVal = sc
			}
		}

		matched := evaluateCondition(actualVal, operation, compareValue)
		if matched {
			returnDataTrue = append(returnDataTrue, item)
		} else {
			returnDataFalse = append(returnDataFalse, item)
		}
	}

	// Nếu không có inputItems nào (ví dụ chạy thử đơn lẻ), tạo dummy item cho nhánh True
	if len(inputItems) == 0 {
		returnDataTrue = append(returnDataTrue, model.Item{
			JSON: map[string]interface{}{"condition": "true", "evaluated": true},
		})
	}

	return [][]model.Item{returnDataTrue, returnDataFalse}, nil
}

func evaluateCondition(actual interface{}, op, target string) bool {
	actualStr := fmt.Sprintf("%v", actual)

	switch op {
	case "equals":
		return actualStr == target
	case "notEquals":
		return actualStr != target
	case "contains":
		return strings.Contains(actualStr, target)
	case "notContains":
		return !strings.Contains(actualStr, target)
	case "isEmpty":
		return actual == nil || actualStr == "" || actualStr == "<nil>"
	case "isNotEmpty":
		return actual != nil && actualStr != "" && actualStr != "<nil>"
	default:
		return actualStr == target
	}
}
