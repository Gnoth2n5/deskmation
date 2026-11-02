package switchnode

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&SwitchNode{})
}

// SwitchNode phân nhánh dữ liệu ra nhiều cổng (0, 1, 2, 3, fallback)
type SwitchNode struct{}

func (n *SwitchNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.switch",
		Name:        "Switch",
		Category:    "logic",
		Description: "Phân nhánh dữ liệu ra đa cổng dựa trên các điều kiện so sánh",
		Icon:        "Shuffle",
		Outputs:     []string{"0", "1", "2", "3", "fallback"},
		Properties:  Properties,
	}
}

