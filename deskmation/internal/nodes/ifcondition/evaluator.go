package ifcondition

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// ConditionRule định nghĩa một quy tắc so sánh điều kiện
type ConditionRule struct {
	Field     string
	Operation string
	Value     string
}

// ExtractRules trích xuất danh sách rules từ parameters của node
func ExtractRules(params map[string]interface{}) []ConditionRule {
	var rules []ConditionRule
	if condList, ok := params["conditions"].([]interface{}); ok && len(condList) > 0 {
		for _, cRaw := range condList {
			if cMap, ok := cRaw.(map[string]interface{}); ok {
				f, _ := cMap["field"].(string)
				op, _ := cMap["operation"].(string)
				v, _ := cMap["value"].(string)
				if op == "" {
					op = "equals"
				}
				rules = append(rules, ConditionRule{Field: f, Operation: op, Value: v})
			}
		}
	}
	if len(rules) == 0 {
		field, _ := params["field"].(string)
		operation, _ := params["operation"].(string)
		val, _ := params["value"].(string)
		if operation == "" {
			operation = "equals"
		}
		rules = append(rules, ConditionRule{Field: field, Operation: operation, Value: val})
	}
	return rules
}

// Execute đánh giá từng phần tử trong inputItems và phân loại vào cổng True (index 0) hoặc False (index 1)
func (n *IfConditionNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	combinator, _ := node.Parameters["combinator"].(string)
	if combinator != "or" {
		combinator = "and"
	}

	rules := ExtractRules(node.Parameters)

	var trueItems []model.Item
	var falseItems []model.Item

	itemsToEval := inputItems
	if len(itemsToEval) == 0 {
		itemsToEval = []model.Item{{JSON: make(map[string]interface{})}}
	}

	for _, item := range itemsToEval {
		matched := EvaluateRules(item, inputItems, execCtx, rules, combinator)
		if matched {
			trueItems = append(trueItems, item)
		} else {
			falseItems = append(falseItems, item)
		}
	}

	return [][]model.Item{trueItems, falseItems}, nil
}

// EvaluateRules đánh giá danh sách rules trên một item
func EvaluateRules(item model.Item, allItems []model.Item, execCtx *model.ExecutionContext, rules []ConditionRule, combinator string) bool {
	if len(rules) == 0 {
		return true
	}

	for _, rule := range rules {
		expectedVal := rule.Value
		if evalV, err := expr.EvaluateString(expectedVal, item, allItems, execCtx); err == nil {
			expectedVal = evalV
		}

		matched := EvaluateSingle(item.JSON, rule.Field, rule.Operation, expectedVal)

		if combinator == "or" && matched {
			return true
		}
		if combinator == "and" && !matched {
			return false
		}
	}

	if combinator == "or" {
		return false
	}
	return true
}

// EvaluateSingle kiểm tra một trường dữ liệu theo phép toán cụ thể
func EvaluateSingle(data map[string]interface{}, field string, operation string, expected string) bool {
	val := expr.ExtractField(data, field)

	switch operation {
	case "equals":
		return fmt.Sprintf("%v", val) == expected
	case "notEquals":
		return fmt.Sprintf("%v", val) != expected
	case "contains":
		return strings.Contains(fmt.Sprintf("%v", val), expected)
	case "notContains":
		return !strings.Contains(fmt.Sprintf("%v", val), expected)
	case "regex":
		matched, err := regexp.MatchString(expected, fmt.Sprintf("%v", val))
		return err == nil && matched
	case "notRegex":
		matched, err := regexp.MatchString(expected, fmt.Sprintf("%v", val))
		return err == nil && !matched
	case "greaterThan":
		fVal, err1 := strconv.ParseFloat(fmt.Sprintf("%v", val), 64)
		fExp, err2 := strconv.ParseFloat(expected, 64)
		return err1 == nil && err2 == nil && fVal > fExp
	case "lessThan":
		fVal, err1 := strconv.ParseFloat(fmt.Sprintf("%v", val), 64)
		fExp, err2 := strconv.ParseFloat(expected, 64)
		return err1 == nil && err2 == nil && fVal < fExp
	case "isBefore":
		tVal := parseFlexibleTime(fmt.Sprintf("%v", val))
		tExp := parseFlexibleTime(expected)
		return !tVal.IsZero() && !tExp.IsZero() && tVal.Before(tExp)
	case "isAfter":
		tVal := parseFlexibleTime(fmt.Sprintf("%v", val))
		tExp := parseFlexibleTime(expected)
		return !tVal.IsZero() && !tExp.IsZero() && tVal.After(tExp)
	case "arrayContains":
		if arr, ok := val.([]interface{}); ok {
			for _, elem := range arr {
				if fmt.Sprintf("%v", elem) == expected {
					return true
				}
			}
		}
		return false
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

func parseFlexibleTime(str string) time.Time {
	str = strings.TrimSpace(str)
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, str); err == nil {
			return t
		}
	}
	return time.Time{}
}
