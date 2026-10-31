package webhooktrigger

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&WebhookTriggerNode{})
}

// WebhookTriggerNode đón nhận các HTTP request từ bên ngoài vào ứng dụng Desktop
type WebhookTriggerNode struct{}

func (n *WebhookTriggerNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.webhookTrigger",
		Name:        "Webhook Trigger",
		Category:    "trigger",
		Description: "Lắng nghe HTTP request cục bộ để kích hoạt tự động hóa",
		Icon:        "Radio",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}
