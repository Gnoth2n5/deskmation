package ifcondition

import (
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func EvaluateCondition(item model.Item, all []model.Item, ctx *model.ExecutionContext, rule ConditionRule) (bool, error) {
	left := expr.ExtractField(item.JSON, rule.Field)
	if strings.Contains(rule.Field, "{{") {
		var err error
		left, err = expr.EvaluateValue(rule.Field, item, all, ctx)
		if err != nil {
			return false, err
		}
	}
	operation := rule.Operation
	if operation == "exists" {
		return left != nil, nil
	}
	if operation == "notExists" {
		return left == nil, nil
	}
	if operation == "isEmpty" || operation == "isNotEmpty" {
		return EvaluateSingle(map[string]interface{}{"value": left}, "value", operation, ""), nil
	}
	right, err := expr.EvaluateValue(rule.Value, item, all, ctx)
	if err != nil {
		return false, err
	}
	leftText, rightText := fmt.Sprint(left), fmt.Sprint(right)
	if rule.IgnoreCase {
		leftText, rightText = strings.ToLower(leftText), strings.ToLower(rightText)
	}
	if operation == "regex" || operation == "notRegex" {
		pattern := rightText
		if rule.IgnoreCase {
			pattern = "(?i)" + pattern
		}
		compiled, err := regexp.Compile(pattern)
		if err != nil {
			return false, fmt.Errorf("Condition pattern is not valid: %w", err)
		}
		matches := compiled.MatchString(leftText)
		if operation == "notRegex" {
			matches = !matches
		}
		return matches, nil
	}
	if operation == "startsWith" {
		return strings.HasPrefix(leftText, rightText), nil
	}
	if operation == "endsWith" {
		return strings.HasSuffix(leftText, rightText), nil
	}
	if rule.DataType == "boolean" {
		leftBool, err := strconv.ParseBool(leftText)
		if err != nil {
			return false, fmt.Errorf("Field %q must contain a boolean", rule.Field)
		}
		rightBool, err := strconv.ParseBool(rightText)
		if err != nil {
			return false, fmt.Errorf("Compare value must contain a boolean")
		}
		if operation == "equals" {
			return leftBool == rightBool, nil
		}
		if operation == "notEquals" {
			return leftBool != rightBool, nil
		}
	}
	numeric := rule.DataType == "number" || operation == "greaterThan" || operation == "lessThan" || operation == "greaterOrEqual" || operation == "lessOrEqual"
	if numeric {
		a, okA := new(big.Rat).SetString(leftText)
		b, okB := new(big.Rat).SetString(rightText)
		if !okA || !okB {
			return false, fmt.Errorf("Condition values must contain numbers")
		}
		comparison := a.Cmp(b)
		switch operation {
		case "equals":
			return comparison == 0, nil
		case "notEquals":
			return comparison != 0, nil
		case "greaterThan":
			return comparison > 0, nil
		case "greaterOrEqual":
			return comparison >= 0, nil
		case "lessThan":
			return comparison < 0, nil
		case "lessOrEqual":
			return comparison <= 0, nil
		}
	}
	if rule.DataType == "object" || rule.DataType == "array" {
		if text, ok := right.(string); ok {
			if err := json.Unmarshal([]byte(text), &right); err != nil {
				return false, fmt.Errorf("Compare value must contain valid JSON")
			}
		}
		a, err := json.Marshal(left)
		if err != nil {
			return false, err
		}
		b, err := json.Marshal(right)
		if err != nil {
			return false, err
		}
		if operation == "equals" {
			return string(a) == string(b), nil
		}
		if operation == "notEquals" {
			return string(a) != string(b), nil
		}
	}
	if rule.IgnoreCase || rule.DataType == "string" {
		return EvaluateSingle(map[string]interface{}{"value": leftText}, "value", operation, rightText), nil
	}
	return EvaluateSingle(map[string]interface{}{"value": left}, "value", operation, rightText), nil
}
