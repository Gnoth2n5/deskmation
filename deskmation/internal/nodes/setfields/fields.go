package setfields

import (
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func applyAssignments(data map[string]interface{}, rows []interface{}, item model.Item, all []model.Item, ctx *model.ExecutionContext) error {
	for _, raw := range rows {
		row, ok := raw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("Assignments must contain rows")
		}
		name, _ := row["name"].(string)
		kind, _ := row["type"].(string)
		key := "stringValue"
		switch kind {
		case "number":
			key = "numberValue"
		case "boolean":
			key = "booleanValue"
		case "object", "array":
			key = "jsonValue"
		}
		value, err := expr.EvaluateValue(row[key], item, all, ctx)
		if err != nil {
			return err
		}
		if kind == "string" || kind == "" {
			if value == nil {
				value = ""
			} else {
				value = fmt.Sprint(value)
			}
		}
		if kind == "number" {
			number, err := strconv.ParseFloat(fmt.Sprint(value), 64)
			if err != nil {
				return fmt.Errorf("Assignment %q must contain a number", name)
			}
			value = number
		}
		if kind == "boolean" {
			boolean, err := strconv.ParseBool(fmt.Sprint(value))
			if err != nil {
				return fmt.Errorf("Assignment %q must contain a boolean", name)
			}
			value = boolean
		}
		if kind == "array" || kind == "object" {
			if text, ok := value.(string); ok {
				if err := json.Unmarshal([]byte(text), &value); err != nil {
					return fmt.Errorf("Assignment %q must contain valid JSON", name)
				}
			}
		}
		if err := expr.SetField(data, name, value); err != nil {
			return err
		}
	}
	return nil
}
