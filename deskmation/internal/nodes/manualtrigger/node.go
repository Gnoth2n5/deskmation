package manualtrigger

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&ManualTriggerNode{})
}

// ManualTriggerNode khởi động workflow thủ công khi người dùng bấm nút Chạy
type ManualTriggerNode struct{}

func (n *ManualTriggerNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.manualTrigger",
		Name:        "Manual Trigger",
		Category:    "trigger",
		Description: "Bắt đầu workflow bằng thao tác bấm nút Chạy thủ công trên giao diện",
		Icon:        "Play",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}
