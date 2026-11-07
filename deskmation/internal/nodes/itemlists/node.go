package itemlists

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&ItemListsNode{})
}

// ItemListsNode thực hiện thao tác danh sách phần tử (tách mảng, gộp mảng, sắp xếp, limit, khử trùng lặp)
type ItemListsNode struct{}

func (n *ItemListsNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.itemLists",
		Name:        "Item Lists",
		Category:    "logic",
		Description: "Split, aggregate, sort, limit, or remove duplicate items",
		Icon:        "ListOrdered",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

