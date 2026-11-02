package sqlite

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&SQLiteNode{})
}

// SQLiteNode thực thi truy vấn SQLite cục bộ
type SQLiteNode struct{}

func (n *SQLiteNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.sqlite",
		Name:        "SQLite",
		Category:    "action",
		Description: "Truy vấn cơ sở dữ liệu SQLite cục bộ",
		Icon:        "Database",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

