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
		Description: "Format dates, calculate dates, or compare two dates",
		Icon:        "Calendar",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

