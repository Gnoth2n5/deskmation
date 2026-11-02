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
		Description: "Chủ động dừng toàn bộ quy trình và thông báo lỗi tùy biến",
		Icon:        "AlertOctagon",
		Outputs:     []string{},
		Properties:  Properties,
	}
}

