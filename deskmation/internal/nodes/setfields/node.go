package setfields

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&SetFieldsNode{})
}

// SetFieldsNode thêm, cập nhật hoặc thay thế các trường JSON trong luồng dữ liệu
type SetFieldsNode struct{}

func (n *SetFieldsNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.set",
		Name:        "Set Fields",
		Category:    "action",
		Description: "Thêm, cập nhật hoặc thay thế các trường dữ liệu JSON cho các node tiếp theo",
		Icon:        "Layers",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}
