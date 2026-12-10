package itemlists

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	nodePkg "deskmation/internal/node"
	"github.com/tiendc/go-deepcopy"
)

// Execute thực hiện các thao tác danh sách phần tử
func (n *ItemListsNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	operation, _ := node.Parameters["operation"].(string)

	switch operation {
	case "splitOutItems":
		field, _ := node.Parameters["fieldToSplitOut"].(string)
		field = strings.TrimSpace(field)
		if field == "" {
			return nil, fmt.Errorf("fieldToSplitOut is required")
		}

		var outputItems []model.Item
		keepFields, _ := node.Parameters["keepOtherFields"].(bool)
		for _, item := range inputItems {
			val := expr.ExtractField(item.JSON, field)
			if arr, ok := val.([]interface{}); ok {
				for _, elem := range arr {
					data := map[string]interface{}{}
					if keepFields {
						if err := deepcopy.Copy(&data, item.JSON); err != nil {
							return nil, err
						}
						expr.DeleteField(data, field)
					}
					if object, ok := elem.(map[string]interface{}); ok {
						for key, value := range object {
							data[key] = value
						}
					} else {
						data["value"] = elem
					}
					outputItems = append(outputItems, model.WithPair(model.Item{JSON: data, Binary: item.Binary}, item))
				}
			}
		}
		return [][]model.Item{outputItems}, nil

	case "concatenateItems":
		destField, _ := node.Parameters["destinationField"].(string)
		destField = strings.TrimSpace(destField)
		if destField == "" {
			destField = "data"
		}

		list := make([]interface{}, len(inputItems))
		for i, item := range inputItems {
			fields, _ := node.Parameters["aggregateFields"].(string)
			if fields == "" {
				list[i] = item.JSON
			} else {
				data := map[string]interface{}{}
				for _, key := range strings.Split(fields, ",") {
					key = strings.TrimSpace(key)
					data[key] = expr.ExtractField(item.JSON, key)
				}
				list[i] = data
			}
		}

		outItem := model.Item{
			PairedItem: model.PairAll(inputItems),
			JSON: map[string]interface{}{
				destField: list,
			},
		}
		return [][]model.Item{{outItem}}, nil

	case "sort":
		sortField, _ := node.Parameters["sortField"].(string)
		sortField = strings.TrimSpace(sortField)
		sortOrder, _ := node.Parameters["sortOrder"].(string)
		sortType, _ := node.Parameters["sortType"].(string)

		items := slices.Clone(inputItems)

		sortFields := []struct{ field, order string }{{sortField, sortOrder}}
		if raw, ok := node.Parameters["sortFields"].([]interface{}); ok && len(raw) > 0 {
			sortFields = nil
			for _, value := range raw {
				if row, ok := value.(map[string]interface{}); ok {
					field, _ := row["field"].(string)
					order, _ := row["order"].(string)
					sortFields = append(sortFields, struct{ field, order string }{field, order})
				}
			}
		}
		sort.SliceStable(items, func(i, j int) bool {
			for _, field := range sortFields {
				a, b := expr.ExtractField(items[i].JSON, field.field), expr.ExtractField(items[j].JSON, field.field)
				if field.order == "desc" {
					a, b = b, a
				}
				textA, textB := fmt.Sprint(a), fmt.Sprint(b)
				numberA, errorA := strconv.ParseFloat(textA, 64)
				numberB, errorB := strconv.ParseFloat(textB, 64)
				if sortType == "number" || (sortType != "string" && errorA == nil && errorB == nil) {
					if numberA == numberB {
						continue
					}
					return numberA < numberB
				}
				if textA == textB {
					continue
				}
				return textA < textB
			}
			return false
		})

		return [][]model.Item{items}, nil

	case "limit":
		maxItems := nodePkg.ToInt(node.Parameters["maxItems"], 10)
		keep, _ := node.Parameters["keep"].(string)

		if maxItems <= 0 || len(inputItems) == 0 {
			return [][]model.Item{{}}, nil
		}

		if len(inputItems) <= maxItems {
			return [][]model.Item{inputItems}, nil
		}

		if keep == "last" {
			return [][]model.Item{inputItems[len(inputItems)-maxItems:]}, nil
		}
		return [][]model.Item{inputItems[:maxItems]}, nil

	case "removeDuplicates":
		compareField, _ := node.Parameters["compareField"].(string)
		compareField = strings.TrimSpace(compareField)

		seen := make(map[string]bool)
		if persistent, _ := node.Parameters["acrossRuns"].(bool); persistent {
			if execCtx == nil {
				return nil, fmt.Errorf("Workflow state is unavailable")
			}
			key := "dedupe:" + node.ID
			stored, ok := execCtx.StaticData[key].(map[string]interface{})
			if !ok {
				stored = map[string]interface{}{}
				execCtx.StaticData[key] = stored
			}
			for key, value := range stored {
				if value == true {
					seen[key] = true
				}
			}
			defer func() {
				for key := range seen {
					stored[key] = true
				}
			}()
		}
		var outputItems []model.Item

		for _, item := range inputItems {
			var key string
			if compareField != "" {
				fields := strings.Split(compareField, ",")
				values := make([]interface{}, len(fields))
				for i, field := range fields {
					values[i] = expr.ExtractField(item.JSON, strings.TrimSpace(field))
				}
				data, _ := json.Marshal(values)
				key = string(data)
			} else {
				dataBytes, _ := json.Marshal(item.JSON)
				key = string(dataBytes)
			}

			if !seen[key] {
				seen[key] = true
				outputItems = append(outputItems, item)
			}
		}

		return [][]model.Item{outputItems}, nil

	case "summarize":
		field, _ := node.Parameters["summaryField"].(string)
		operation, _ := node.Parameters["aggregation"].(string)
		value := float64(len(inputItems))
		if operation == "sum" {
			value = 0
			for _, item := range inputItems {
				number, err := strconv.ParseFloat(fmt.Sprint(expr.ExtractField(item.JSON, field)), 64)
				if err != nil {
					return nil, fmt.Errorf("Summary field must contain numbers")
				}
				value += number
			}
		}
		return [][]model.Item{{{JSON: map[string]interface{}{"value": value, "count": len(inputItems)}, PairedItem: model.PairAll(inputItems)}}}, nil
	default:
		return nil, fmt.Errorf("Operation '%s' is not supported", operation)
	}
}
