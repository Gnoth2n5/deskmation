package setfields

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"github.com/tiendc/go-deepcopy"
)

// Execute gán và biến đổi các trường dữ liệu cho từng item
func (n *SetFieldsNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	mode, _ := node.Parameters["mode"].(string)
	fieldsRaw, _ := node.Parameters["fields"].(string)
	fieldsList, _ := node.Parameters["fieldsList"].([]interface{})
	editor, _ := node.Parameters["fieldEditor"].(string)
	if editor != "" && editor != "manual" && editor != "json" && editor != "combined" {
		return nil, fmt.Errorf("Field editor is invalid. Select Fields or JSON.")
	}
	if editor == "manual" {
		fieldsRaw = ""
		fieldsList = nil
	}
	if editor == "json" {
		fieldsList = nil
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		merged := make(map[string]interface{})
		if mode != "replace" {
			if err := deepcopy.Copy(&merged, item.JSON); err != nil {
				return nil, err
			}
		}

		if fields, _ := node.Parameters["includeFields"].(string); fields != "" {
			selected := map[string]interface{}{}
			for _, field := range strings.Split(fields, ",") {
				field = strings.TrimSpace(field)
				if field != "" {
					if err := expr.SetField(selected, field, expr.ExtractField(merged, field)); err != nil {
						return nil, err
					}
				}
			}
			merged = selected
		}
		if fields, _ := node.Parameters["excludeFields"].(string); fields != "" {
			for _, field := range strings.Split(fields, ",") {
				expr.DeleteField(merged, strings.TrimSpace(field))
			}
		}
		assignments, _ := node.Parameters["assignments"].([]interface{})
		if editor == "json" {
			assignments = nil
		}
		// 1. Áp dụng các fields từ visual Key-Value builder
		for _, fRaw := range fieldsList {
			if fMap, ok := fRaw.(map[string]interface{}); ok {
				name, _ := fMap["name"].(string)
				val, _ := fMap["value"].(string)
				name = strings.TrimSpace(name)
				if name != "" {
					evalVal, err := expr.EvaluateString(val, item, itemsToProcess, execCtx)
					if err != nil {
						return nil, err
					}
					val = evalVal
					merged[name] = autoCast(val)
				}
			}
		}

		if err := applyAssignments(merged, assignments, item, itemsToProcess, execCtx); err != nil {
			return nil, err
		}
		// 2. Áp dụng raw JSON fields nếu có
		if strings.TrimSpace(fieldsRaw) != "" {
			evalRaw := fieldsRaw
			evaluated, err := expr.EvaluateString(fieldsRaw, item, itemsToProcess, execCtx)
			if err != nil {
				return nil, err
			}
			if evaluated != "" {
				evalRaw = evaluated
			}

			var extraMap map[string]interface{}
			if err := json.Unmarshal([]byte(evalRaw), &extraMap); err != nil {
				return nil, fmt.Errorf("Fields must be a valid JSON object: %w", err)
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
	var v any
	if json.Unmarshal([]byte(trimmed), &v) == nil {
		return v
	}
	return val
}
