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
		Type:                 "deskmation.discord",
		Name:                 "Discord",
		Category:             "action",
		Description:          "Send messages through a Discord webhook",
		Icon:                 "MessageCircle",
		Outputs:              []string{"main"},
		Properties:           Properties,
		SupportedCredentials: []string{"discordWebhook"},
	}
}
