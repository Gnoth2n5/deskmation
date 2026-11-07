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
		Description: "Hash data, create an HMAC, or convert Base64 text",
		Icon:        "Key",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

