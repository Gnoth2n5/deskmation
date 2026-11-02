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
		Description: "Lọc các phần tử dữ liệu thỏa mãn điều kiện logic",
		Icon:        "Filter",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

