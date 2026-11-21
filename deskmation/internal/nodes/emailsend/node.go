package emailsend

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&EmailSendNode{})
}

// EmailSendNode gửi email báo cáo qua máy chủ SMTP
type EmailSendNode struct{}

func (n *EmailSendNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:                 "deskmation.emailSend",
		Name:                 "Email Send",
		Category:             "action",
		Description:          "Send email through an SMTP server",
		Icon:                 "Mail",
		Outputs:              []string{"main"},
		Properties:           Properties,
		SupportedCredentials: []string{"smtp"},
	}
}
