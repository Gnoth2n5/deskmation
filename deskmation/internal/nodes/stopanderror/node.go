package stopanderror

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&StopAndErrorNode{})
}

// StopAndErrorNode chủ động dừng workflow và ném lỗi
type StopAndErrorNode struct{}

func (n *StopAndErrorNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.stopAndError",
		Name:        "Stop and Error",
		Category:    "logic",
		Description: "Stop execution with a custom error",
		Icon:        "AlertOctagon",
		Outputs:     []string{},
		Properties:  Properties,
	}
}

