package datetime

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&DateTimeNode{})
}

// DateTimeNode định dạng, cộng trừ ngày giờ và tính khoảng cách thời gian
type DateTimeNode struct{}

func (n *DateTimeNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.dateTime",
		Name:        "Date & Time",
		Category:    "action",
		Description: "Định dạng chuỗi ngày tháng, cộng trừ thời gian và chuyển đổi múi giờ",
		Icon:        "Calendar",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

