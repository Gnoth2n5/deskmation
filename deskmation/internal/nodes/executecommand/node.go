package executecommand

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&ExecuteCommandNode{})
}

// ExecuteCommandNode chạy câu lệnh CLI trên hệ điều hành
type ExecuteCommandNode struct{}

func (n *ExecuteCommandNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.executeCommand",
		Name:        "Execute Command",
		Category:    "action",
		Description: "Run a command in the system shell",
		Icon:        "Terminal",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

