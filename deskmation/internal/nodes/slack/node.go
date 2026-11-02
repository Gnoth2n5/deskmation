package slack

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&SlackNode{})
}

// SlackNode gửi thông báo tới kênh Slack qua Webhook
type SlackNode struct{}

func (n *SlackNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.slack",
		Name:        "Slack",
		Category:    "action",
		Description: "Gửi tin nhắn hoặc thông báo vào kênh Slack qua Webhook",
		Icon:        "Hash",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

