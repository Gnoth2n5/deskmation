package compression

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&CompressionNode{})
}

// CompressionNode thực hiện nén và giải nén tệp tin (Zip, Gzip)
type CompressionNode struct{}

func (n *CompressionNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.compression",
		Name:        "Compression",
		Category:    "action",
		Description: "Nén và giải nén tệp tin/thư mục (Zip, Gzip) hoàn toàn bằng Go native",
		Icon:        "Archive",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

