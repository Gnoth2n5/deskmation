package filter

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&FilterNode{})
}

// FilterNode lọc danh sách items theo điều kiện logic
type FilterNode struct{}

func (n *FilterNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.filter",
		Name:        "Filter",
		Category:    "logic",
		Description: "Keep items that match the conditions",
		Icon:        "Filter",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

