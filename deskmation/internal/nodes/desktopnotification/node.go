package desktopnotification

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&DesktopNotificationNode{})
}

// DesktopNotificationNode hiển thị popup thông báo native trên hệ điều hành
type DesktopNotificationNode struct{}

func (n *DesktopNotificationNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.desktopNotification",
		Name:        "Desktop Notification",
		Category:    "action",
		Description: "Hiển thị thông báo popup native trên máy tính người dùng",
		Icon:        "Bell",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

