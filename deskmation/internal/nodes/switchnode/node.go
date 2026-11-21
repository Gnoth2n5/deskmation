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
		Type:           "deskmation.switch",
		DefaultVersion: 2,
		Name:           "Switch",
		Category:       "logic",
		Description:    "Route items to outputs with matching rules",
		Icon:           "Shuffle",
		Outputs:        []string{"0", "1", "2", "3", "fallback"},
		Properties:     Properties,
	}
}
