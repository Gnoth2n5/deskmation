package htmlextract

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&HTMLExtractNode{})
}

// HTMLExtractNode bóc tách thông tin từ mã nguồn HTML bằng CSS Selector
type HTMLExtractNode struct{}

func (n *HTMLExtractNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.htmlExtract",
		Name:        "HTML Extract",
		Category:    "action",
		Description: "Extract text, HTML, or attributes with CSS selectors",
		Icon:        "CodeXml",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

