package code

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&CodeNode{})
}

// CodeNode thực thi mã JavaScript tùy chỉnh trong sandbox an toàn Goja
type CodeNode struct{}

func (n *CodeNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.code",
		Name:        "Code (JavaScript)",
		Category:    "action",
		Description: "Chạy JavaScript để chuyển đổi, lọc, tính toán dữ liệu bằng engine nhúng Goja",
		Icon:        "Code2",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}
