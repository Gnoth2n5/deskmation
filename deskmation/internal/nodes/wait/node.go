package wait

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&WaitNode{})
}

// WaitNode tạm dừng thực thi luồng trong một khoảng thời gian có thể hủy an toàn
type WaitNode struct{}

func (n *WaitNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.wait",
		Name:        "Wait",
		Category:    "logic",
		Description: "Tạm dừng luồng công việc trong khoảng thời gian chỉ định (hỗ trợ hủy an toàn)",
		Icon:        "Hourglass",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

