package ifcondition

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"deskmation/internal/model"
)

// Execute đánh giá từng phần tử trong inputItems và phân loại vào cổng True (index 0) hoặc False (index 1)
func (n *IfConditionNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	field, _ := node.Parameters["field"].(string)
	operation, _ := node.Parameters["operation"].(string)
	expectedVal, _ := node.Parameters["value"].(string)

	if operation == "" {
		operation = "equals"
	}

	var trueItems []model.Item
	var falseItems []model.Item

	// Nếu không có dữ liệu vào, tạo một item trống để đánh giá
	itemsToEval := inputItems
	if len(itemsToEval) == 0 {
		itemsToEval = []model.Item{{JSON: make(map[string]interface{})}}
	}

	for _, item := range itemsToEval {
		matched := evaluateCondition(item.JSON, field, operation, expectedVal)
		if matched {
			trueItems = append(trueItems, item)
		} else {
			falseItems = append(falseItems, item)
		}
	}

	// Trả về mảng 2 chiều theo đúng thứ tự outputs: [trueItems, falseItems]
	return [][]model.Item{trueItems, falseItems}, nil
}

func evaluateCondition(data map[string]interface{}, field string, operation string, expected string) bool {
	val := extractField(data, field)

	switch operation {
	case "equals":
		return fmt.Sprintf("%v", val) == expected
	case "notEquals":
		return fmt.Sprintf("%v", val) != expected
	case "contains":
		return strings.Contains(fmt.Sprintf("%v", val), expected)
	case "notContains":
		return !strings.Contains(fmt.Sprintf("%v", val), expected)
	case "greaterThan":
		fVal, err1 := strconv.ParseFloat(fmt.Sprintf("%v", val), 64)
		fExp, err2 := strconv.ParseFloat(expected, 64)
		return err1 == nil && err2 == nil && fVal > fExp
	case "lessThan":
		fVal, err1 := strconv.ParseFloat(fmt.Sprintf("%v", val), 64)
		fExp, err2 := strconv.ParseFloat(expected, 64)
		return err1 == nil && err2 == nil && fVal < fExp
	case "isEmpty":
		if val == nil {
			return true
		}
		str := strings.TrimSpace(fmt.Sprintf("%v", val))
		return str == "" || str == "<nil>" || str == "[]" || str == "{}"
	case "isNotEmpty":
		if val == nil {
			return false
		}
		str := strings.TrimSpace(fmt.Sprintf("%v", val))
		return str != "" && str != "<nil>" && str != "[]" && str != "{}"
	default:
		return false
	}
}

// extractField hỗ trợ truy xuất nested key như "data.user.name"
func extractField(data map[string]interface{}, path string) interface{} {
	if data == nil {
		return nil
	}
	if val, ok := data[path]; ok {
		return val
	}

	parts := strings.Split(path, ".")
	var current interface{} = data

	for _, part := range parts {
		if m, ok := current.(map[string]interface{}); ok {
			current = m[part]
		} else {
			return nil
		}
	}
	return current
}
