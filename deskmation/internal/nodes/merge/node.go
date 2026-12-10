package merge

import (
	"context"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"encoding/json"
	"fmt"
	"github.com/tiendc/go-deepcopy"
	"strconv"
	"strings"
)

func init() { node.Register(&MergeNode{}) }

type MergeNode struct{}

func InputCount(current *model.Node) (int, error) {
	mode, _ := current.Parameters["mode"].(string)
	if mode == "fields" || mode == "position" {
		return 2, nil
	}
	value := current.Parameters["inputCount"]
	if text, ok := value.(string); ok {
		if strings.Contains(text, "{{") {
			return 8, nil
		}
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return 0, fmt.Errorf("Select a whole number of Merge inputs")
		}
		value = number
	}
	count := node.ToInt(value, 2)
	if number, ok := value.(float64); ok && number != float64(count) {
		return 0, fmt.Errorf("Select a whole number of Merge inputs")
	}
	if count < 2 || count > 8 {
		return 0, fmt.Errorf("Select from 2 to 8 Merge inputs")
	}
	return count, nil
}

func (*MergeNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.merge", Name: "Merge", Category: "logic", Icon: "GitFork", Description: "Combine two inputs by appending items, matching fields, or matching positions", Inputs: []string{"Input 1", "Input 2"}, Outputs: []string{"main"}, Properties: []model.PropertyDefinition{
		{Name: "mode", DisplayName: "Mode", Type: "options", Default: "append", Options: []model.PropertyOption{{Name: "Append", Value: "append"}, {Name: "Match fields", Value: "fields"}, {Name: "Match positions", Value: "position"}, {Name: "SQL Query", Value: "sql"}}},
		{Name: "field1", DisplayName: "Input 1 field", Type: "string", Default: "id", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"fields"}}}},
		{Name: "field2", DisplayName: "Input 2 field", Type: "string", Default: "id", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"fields"}}}},
		{Name: "includeUnmatched", DisplayName: "Include unmatched items", Type: "boolean", Default: false, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"fields", "position"}}}},
		{Name: "inputCount", DisplayName: "Number of inputs", Type: "number", Default: 2, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"append", "sql"}}}},
		{Name: "joinMode", DisplayName: "Join", Type: "options", Default: "legacy", Options: []model.PropertyOption{{Name: "Keep saved join", Value: "legacy"}, {Name: "Matching rows", Value: "inner"}, {Name: "Keep all Input 1 rows", Value: "left"}, {Name: "Keep all Input 2 rows", Value: "right"}, {Name: "Keep all rows", Value: "full"}}, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"fields", "position"}}}},
		{Name: "query", DisplayName: "SQL query", Type: "textarea", Default: "SELECT * FROM input1", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"sql"}}}},
	}}
}
func (*MergeNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil {
		return nil, fmt.Errorf("Run Merge with its two input connections")
	}
	left, right := execution.GetNodeInput(current.ID, 0), execution.GetNodeInput(current.ID, 1)
	count, err := InputCount(current)
	if err != nil {
		return nil, err
	}
	mode, _ := current.Parameters["mode"].(string)
	if mode == "" || mode == "append" {
		out := []model.Item{}
		for i := 0; i < count; i++ {
			out = append(out, execution.GetNodeInput(current.ID, i)...)
		}
		return [][]model.Item{out}, nil
	}
	if mode == "sql" {
		return queryInputs(ctx, execution, current, count)
	}
	if node.ToInt(current.Parameters["inputCount"], 2) > 2 {
		for index := 2; index < 8; index++ {
			if len(execution.GetNodeInput(current.ID, index)) > 0 {
				return nil, fmt.Errorf("A join accepts two inputs. Disconnect the additional inputs.")
			}
		}
	}
	keep, _ := current.Parameters["includeUnmatched"].(bool)
	join, _ := current.Parameters["joinMode"].(string)
	keepLeft, keepRight := keep, keep
	switch join {
	case "", "legacy":
	case "inner":
		keepLeft = false
		keepRight = false
	case "left":
		keepLeft = true
		keepRight = false
	case "right":
		keepLeft = false
		keepRight = true
	case "full":
		keepLeft = true
		keepRight = true
	default:
		return nil, fmt.Errorf("Select a supported join")
	}
	result := []model.Item{}
	used := map[int]bool{}
	combine := func(a, b model.Item) (model.Item, error) {
		var combined model.Item
		if err := deepcopy.Copy(&combined, a); err != nil {
			return combined, err
		}
		if combined.JSON == nil {
			combined.JSON = map[string]interface{}{}
		}
		for key, value := range b.JSON {
			combined.JSON[key] = value
		}
		if len(b.Binary) > 0 && combined.Binary == nil {
			combined.Binary = map[string]model.BinaryData{}
		}
		for key, value := range b.Binary {
			combined.Binary[key] = value
		}
		combined.PairedItem = model.PairAll([]model.Item{a, b})
		return combined, nil
	}
	field1, _ := current.Parameters["field1"].(string)
	field2, _ := current.Parameters["field2"].(string)
	keys := map[string][]int{}
	keyFor := func(item model.Item, field string) (string, error) {
		if field == "" {
			return "", fmt.Errorf("Select the fields to match")
		}
		value := expr.ExtractField(item.JSON, field)
		if value == nil {
			return "", fmt.Errorf("Merge field %q is missing", field)
		}
		raw, err := json.Marshal(value)
		return string(raw), err
	}
	if mode == "fields" {
		for index, item := range right {
			key, err := keyFor(item, field2)
			if err != nil {
				return nil, err
			}
			keys[key] = append(keys[key], index)
		}
	} else if mode != "position" {
		return nil, fmt.Errorf("Select a supported merge mode")
	}
	for index, item := range left {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		matches := []int{}
		if mode == "position" {
			if index < len(right) {
				matches = append(matches, index)
			}
		} else {
			key, err := keyFor(item, field1)
			if err != nil {
				return nil, err
			}
			matches = keys[key]
		}
		if len(matches) == 0 && keepLeft {
			result = append(result, item)
		}
		for _, other := range matches {
			combined, err := combine(item, right[other])
			if err != nil {
				return nil, err
			}
			result = append(result, combined)
			used[other] = true
		}
	}
	if keepRight {
		for index, item := range right {
			if !used[index] {
				result = append(result, item)
			}
		}
	}
	return [][]model.Item{result}, nil
}
