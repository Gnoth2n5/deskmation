package code

import (
	"deskmation/internal/model"
	"encoding/json"
	"fmt"
	"strconv"
)

func codePairs(raw interface{}, input []model.Item, ctx *model.ExecutionContext) ([]model.ItemLink, error) {
	if rows, ok := raw.([]interface{}); ok {
		links := []model.ItemLink{}
		for _, row := range rows {
			found, err := codePairs(row, input, ctx)
			if err != nil {
				return nil, err
			}
			links = append(links, found...)
		}
		return links, nil
	}
	if rows, ok := raw.([]model.ItemLink); ok {
		return rows, nil
	}
	if row, ok := raw.(map[string]interface{}); ok {
		if id, ok := row["nodeId"].(string); ok && id != "" {
			data, err := json.Marshal(row)
			if err != nil {
				return nil, err
			}
			var link model.ItemLink
			if err := json.Unmarshal(data, &link); err != nil {
				return nil, err
			}
			if link.ItemIndex < 0 || link.OutputIndex < 0 || link.RunIndex < 0 {
				return nil, fmt.Errorf("pairedItem indexes must be nonnegative")
			}
			return []model.ItemLink{link}, nil
		}
		if port, exists := row["input"]; exists {
			index, err := strconv.Atoi(fmt.Sprint(port))
			if err != nil || index < 0 || ctx == nil {
				return nil, fmt.Errorf("pairedItem refers to an unavailable input")
			}
			input = ctx.GetNodeInput(ctx.CurrentNodeID, index)
		}
		raw = row["item"]
	}
	index, err := strconv.Atoi(fmt.Sprint(raw))
	if err != nil || index < 0 || index >= len(input) {
		return nil, fmt.Errorf("pairedItem must refer to an available input item")
	}
	return model.PairAll(input[index : index+1]), nil
}

func normalizeLinkedItem(raw interface{}, bin map[string]model.BinaryData, input []model.Item, ctx *model.ExecutionContext, fallback *model.Item) (model.Item, error) {
	item := normalizeItem(raw, bin)
	if row, ok := raw.(map[string]interface{}); ok {
		if pairing, exists := row["pairedItem"]; exists {
			links, err := codePairs(pairing, input, ctx)
			if err != nil {
				return item, err
			}
			item.PairedItem = links
			return item, nil
		}
	}
	if fallback != nil {
		item = model.WithPair(item, *fallback)
	}
	return item, nil
}
