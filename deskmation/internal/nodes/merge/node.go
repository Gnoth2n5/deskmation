package merge

import (
	"context"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"encoding/json"
	"fmt"
	"github.com/tiendc/go-deepcopy"
)

func init() { node.Register(&MergeNode{}) }

type MergeNode struct{}

func (*MergeNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.merge", Name: "Merge", Category: "logic", Icon: "GitFork", Description: "Combine two inputs by appending items, matching fields, or matching positions", Inputs: []string{"Input 1", "Input 2"}, Outputs: []string{"main"}, Properties: []model.PropertyDefinition{
		{Name: "mode", DisplayName: "Mode", Type: "options", Default: "append", Options: []model.PropertyOption{{Name: "Append", Value: "append"}, {Name: "Match fields", Value: "fields"}, {Name: "Match positions", Value: "position"}, {Name: "SQL Query", Value: "sql"}}},
		{Name: "field1", DisplayName: "Input 1 field", Type: "string", Default: "id", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"fields"}}}},
		{Name: "field2", DisplayName: "Input 2 field", Type: "string", Default: "id", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"fields"}}}},
		{Name: "includeUnmatched", DisplayName: "Include unmatched items", Type: "boolean", Default: false, Description: "Keep items that have no match. Input 2 replaces fields with the same name."},
		{Name: "inputCount", DisplayName: "Number of inputs", Type: "number", Default: 2},
		{Name: "joinMode", DisplayName: "Join", Type: "options", Default: "legacy", Options: []model.PropertyOption{{Name: "Use include unmatched", Value: "legacy"}, {Name: "Inner join", Value: "inner"}, {Name: "Left join", Value: "left"}, {Name: "Right join", Value: "right"}, {Name: "Full join", Value: "full"}}},
		{Name: "query", DisplayName: "SQL query", Type: "textarea", Default: "SELECT * FROM input1", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"sql"}}}},
	}}
}
func (*MergeNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil {
		return nil, fmt.Errorf("Run Merge with its two input connections")
	}
	left, right := execution.GetNodeInput(current.ID, 0), execution.GetNodeInput(current.ID, 1)
	count := node.ToInt(current.Parameters["inputCount"], 2)
	if count < 2 || count > 8 {
		return nil, fmt.Errorf("Use from 2 to 8 Merge inputs")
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
	if count != 2 {
		return nil, fmt.Errorf("Use two inputs for a field or position join")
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
