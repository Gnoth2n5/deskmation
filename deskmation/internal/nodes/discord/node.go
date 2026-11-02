package discord

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&DiscordNode{})
}

// DiscordNode gửi thông báo tới kênh Discord qua Webhook
type DiscordNode struct{}

func (n *DiscordNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.discord",
		Name:        "Discord",
		Category:    "action",
		Description: "Gửi tin nhắn hoặc thông báo vào kênh Discord qua Webhook",
		Icon:        "MessageCircle",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

