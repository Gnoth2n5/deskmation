package itemlists

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func toInt(v interface{}, defaultVal int) int {
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	case int64:
		return int(val)
	default:
		return defaultVal
	}
}

// Execute thực hiện các thao tác danh sách phần tử
func (n *ItemListsNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	operation, _ := node.Parameters["operation"].(string)

	switch operation {
	case "splitOutItems":
		field, _ := node.Parameters["fieldToSplitOut"].(string)
		field = strings.TrimSpace(field)
		if field == "" {
			return nil, fmt.Errorf("trường cần tách mảng (fieldToSplitOut) không được để trống")
		}

		var outputItems []model.Item
		for _, item := range inputItems {
			val := expr.ExtractField(item.JSON, field)
			if arr, ok := val.([]interface{}); ok {
				for _, elem := range arr {
					if elemMap, ok := elem.(map[string]interface{}); ok {
						outputItems = append(outputItems, model.Item{JSON: elemMap})
					} else {
						outputItems = append(outputItems, model.Item{
							JSON: map[string]interface{}{"value": elem},
						})
					}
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
			list[i] = item.JSON
		}

		outItem := model.Item{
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

		items := make([]model.Item, len(inputItems))
		copy(items, inputItems)

		sort.SliceStable(items, func(i, j int) bool {
			vA := expr.ExtractField(items[i].JSON, sortField)
			vB := expr.ExtractField(items[j].JSON, sortField)

			fA, errA := strconv.ParseFloat(fmt.Sprintf("%v", vA), 64)
			fB, errB := strconv.ParseFloat(fmt.Sprintf("%v", vB), 64)

			var less bool
			if sortType == "number" || (sortType != "string" && errA == nil && errB == nil) {
				less = fA < fB
			} else {
				less = fmt.Sprintf("%v", vA) < fmt.Sprintf("%v", vB)
			}

			if sortOrder == "desc" {
				return !less
			}
			return less
		})

		return [][]model.Item{items}, nil

	case "limit":
		maxItems := toInt(node.Parameters["maxItems"], 10)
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
		var outputItems []model.Item

		for _, item := range inputItems {
			var key string
			if compareField != "" {
				key = fmt.Sprintf("%v", expr.ExtractField(item.JSON, compareField))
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

	default:
		return nil, fmt.Errorf("thao tác '%s' không được hỗ trợ", operation)
	}
}

