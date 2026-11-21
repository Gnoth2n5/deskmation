package model

import (
	"fmt"
	"slices"
)

// WithPair keeps the input references when a node creates new data.
func WithPair(item Item, input Item) Item {
	item.PairedItem = slices.Clone(input.PairedItem)
	return item
}

func PairAll(input []Item) []ItemLink {
	links := []ItemLink{}
	for _, item := range input {
		for _, link := range item.PairedItem {
			if !slices.Contains(links, link) {
				links = append(links, link)
			}
		}
	}
	return links
}

func (c *ExecutionContext) LinkInputs(input []Item, sources []InputSource) []Item {
	linked := slices.Clone(input)
	offset := 0
	for _, source := range sources {
		run := c.LastRunIndex(source.NodeID)
		for index := range source.Data {
			if offset >= len(linked) {
				return linked
			}
			linked[offset].PairedItem = []ItemLink{{NodeID: source.NodeID, OutputIndex: source.OutputIndex, ItemIndex: index, RunIndex: run}}
			offset++
		}
	}
	return linked
}

func (c *ExecutionContext) LastRunIndex(id string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return max(0, len(c.RunOutputs[id])-1)
}

func (c *ExecutionContext) GetRunOutput(id string, output, run int) []Item {
	c.mu.RLock()
	defer c.mu.RUnlock()
	runs := c.RunOutputs[id]
	if run < 0 {
		run = len(runs) - 1
	}
	if run < 0 || run >= len(runs) || output < 0 || output >= len(runs[run]) {
		return nil
	}
	return runs[run][output]
}

func (c *ExecutionContext) LinkedItem(item Item, id string) (Item, error) {
	matches, err := c.LinkedItems(item, id)
	if err != nil {
		return Item{}, err
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return Item{}, fmt.Errorf("Multiple items from %q match this item. Use .first(), .all(), or .itemMatching(index)", id)
	}
	items := c.GetNodeOutput(id, 0)
	if len(item.PairedItem) == 0 && len(items) == 1 {
		return items[0], nil
	}
	return Item{}, fmt.Errorf("No linked item from %q exists. Preserve pairedItem or select .first() or .all()", id)
}

func (c *ExecutionContext) LinkedItems(item Item, id string) ([]Item, error) {
	matches := map[ItemLink]Item{}
	visited := map[ItemLink]bool{}
	var visit func([]ItemLink, int) error
	visit = func(links []ItemLink, depth int) error {
		if depth > 1000 {
			return fmt.Errorf("Item linking exceeds the supported depth")
		}
		for _, link := range links {
			if visited[link] {
				continue
			}
			visited[link] = true
			items := c.GetRunOutput(link.NodeID, link.OutputIndex, link.RunIndex)
			if link.ItemIndex < 0 || link.ItemIndex >= len(items) {
				return fmt.Errorf("The linked item from %q is unavailable. Run previous nodes", link.NodeID)
			}
			parent := items[link.ItemIndex]
			if link.NodeID == id {
				matches[link] = parent
			} else if err := visit(parent.PairedItem, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(item.PairedItem, 0); err != nil {
		return nil, err
	}
	links := make([]ItemLink, 0, len(matches))
	for link := range matches {
		links = append(links, link)
	}
	slices.SortFunc(links, func(a, b ItemLink) int {
		if a.RunIndex != b.RunIndex {
			return a.RunIndex - b.RunIndex
		}
		if a.OutputIndex != b.OutputIndex {
			return a.OutputIndex - b.OutputIndex
		}
		return a.ItemIndex - b.ItemIndex
	})
	items := make([]Item, len(links))
	for i, link := range links {
		items[i] = matches[link]
	}
	return items, nil
}

func PairOutputs(outputs [][]Item, input []Item) {
	for _, items := range outputs {
		for index := range items {
			if len(items[index].PairedItem) > 0 {
				continue
			}
			if len(input) == 1 {
				items[index] = WithPair(items[index], input[0])
			} else if len(items) == len(input) {
				items[index] = WithPair(items[index], input[index])
			}
		}
	}
}
