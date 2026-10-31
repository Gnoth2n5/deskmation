package setfields

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// Execute gán và biến đổi các trường dữ liệu cho từng item
func (n *SetFieldsNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	mode, _ := node.Parameters["mode"].(string)
	fieldsRaw, _ := node.Parameters["fields"].(string)
	fieldsList, _ := node.Parameters["fieldsList"].([]interface{})

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		merged := make(map[string]interface{})
		if mode != "replace" {
			for k, v := range item.JSON {
				merged[k] = v
			}
		}

		// 1. Áp dụng các fields từ visual Key-Value builder
		for _, fRaw := range fieldsList {
			if fMap, ok := fRaw.(map[string]interface{}); ok {
				name, _ := fMap["name"].(string)
				val, _ := fMap["value"].(string)
				name = strings.TrimSpace(name)
				if name != "" {
					if evalVal, err := expr.EvaluateString(val, item, itemsToProcess, execCtx); err == nil {
						val = evalVal
					}
					merged[name] = autoCast(val)
				}
			}
		}

		// 2. Áp dụng raw JSON fields nếu có
		if strings.TrimSpace(fieldsRaw) != "" {
			evalRaw := fieldsRaw
			if evaluated, err := expr.EvaluateString(fieldsRaw, item, itemsToProcess, execCtx); err == nil && evaluated != "" {
				evalRaw = evaluated
			}

			var extraMap map[string]interface{}
			if err := json.Unmarshal([]byte(evalRaw), &extraMap); err != nil {
				return nil, fmt.Errorf("tham số 'fields' phải là JSON Object hợp lệ: %w", err)
			}
			for k, v := range extraMap {
				merged[k] = v
			}
		}

		outputItems = append(outputItems, model.Item{
			JSON:   merged,
			Binary: item.Binary,
		})
	}

	return [][]model.Item{outputItems}, nil
}

func autoCast(val string) interface{} {
	trimmed := strings.TrimSpace(val)
	if trimmed == "true" {
		return true
	}
	if trimmed == "false" {
		return false
	}
	if trimmed == "null" {
		return nil
	}
	if n, err := strconv.ParseFloat(trimmed, 64); err == nil && !strings.Contains(trimmed, " ") {
		// Nếu là số nguyên vừa vặn
		if n == float64(int64(n)) && !strings.Contains(trimmed, ".") {
			return int64(n)
		}
		return n
	}
	return val
}
