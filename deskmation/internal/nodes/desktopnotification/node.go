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
		Description: "Send a desktop notification",
		Icon:        "Bell",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

