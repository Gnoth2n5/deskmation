package crypto

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&CryptoNode{})
}

// CryptoNode thực hiện mã hóa, băm dữ liệu và encode/decode
type CryptoNode struct{}

func (n *CryptoNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.crypto",
		Name:        "Crypto",
		Category:    "action",
		Description: "Băm dữ liệu (MD5, SHA), tạo chữ ký HMAC và mã hóa/giải mã Base64",
		Icon:        "Key",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

