package telegram

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&TelegramNode{})
}

// TelegramNode gửi tin nhắn qua Telegram Bot REST API
type TelegramNode struct{}

func (n *TelegramNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.telegram",
		Name:        "Telegram",
		Category:    "action",
		Description: "Gửi tin nhắn hoặc thông báo qua Telegram Bot",
		Icon:        "Send",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

