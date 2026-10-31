package ifcondition

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

type conditionRule struct {
	field     string
	operation string
	value     string
}

// Execute đánh giá từng phần tử trong inputItems và phân loại vào cổng True (index 0) hoặc False (index 1)
func (n *IfConditionNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	combinator, _ := node.Parameters["combinator"].(string)
	if combinator != "or" {
		combinator = "and"
	}

	// 1. Thu thập danh sách các điều kiện cần kiểm tra
	var rules []conditionRule

	// Kiểm tra xem có cấu hình đa điều kiện 'conditions' không
	if condList, ok := node.Parameters["conditions"].([]interface{}); ok && len(condList) > 0 {
		for _, cRaw := range condList {
			if cMap, ok := cRaw.(map[string]interface{}); ok {
				f, _ := cMap["field"].(string)
				op, _ := cMap["operation"].(string)
				v, _ := cMap["value"].(string)
				if op == "" {
					op = "equals"
				}
				rules = append(rules, conditionRule{field: f, operation: op, value: v})
			}
		}
	}

	// Nếu không có mảng 'conditions', fallback về điều kiện đơn lẻ
	if len(rules) == 0 {
		field, _ := node.Parameters["field"].(string)
		operation, _ := node.Parameters["operation"].(string)
		val, _ := node.Parameters["value"].(string)
		if operation == "" {
			operation = "equals"
		}
		rules = append(rules, conditionRule{field: field, operation: operation, value: val})
	}

	var trueItems []model.Item
	var falseItems []model.Item

	itemsToEval := inputItems
	if len(itemsToEval) == 0 {
		itemsToEval = []model.Item{{JSON: make(map[string]interface{})}}
	}

	for _, item := range itemsToEval {
		matched := evaluateRules(item, inputItems, execCtx, rules, combinator)
		if matched {
			trueItems = append(trueItems, item)
		} else {
			falseItems = append(falseItems, item)
		}
	}

	return [][]model.Item{trueItems, falseItems}, nil
}

func evaluateRules(item model.Item, allItems []model.Item, execCtx *model.ExecutionContext, rules []conditionRule, combinator string) bool {
	if len(rules) == 0 {
		return true
	}

	for _, rule := range rules {
		// Hỗ trợ biểu thức động trên expected value
		expectedVal := rule.value
		if evalV, err := expr.EvaluateString(expectedVal, item, allItems, execCtx); err == nil {
			expectedVal = evalV
		}

		matched := evaluateSingle(item.JSON, rule.field, rule.operation, expectedVal)

		if combinator == "or" && matched {
			return true // Trong phép OR, chỉ cần 1 điều kiện đúng là True
		}
		if combinator == "and" && !matched {
			return false // Trong phép AND, 1 điều kiện sai là False
		}
	}

	// Kết thúc vòng lặp
	if combinator == "or" {
		return false // Không có điều kiện nào đúng
	}
	return true // Tất cả điều kiện đều đúng
}

func evaluateSingle(data map[string]interface{}, field string, operation string, expected string) bool {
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
