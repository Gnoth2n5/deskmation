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
		Type:                 "deskmation.sqlite",
		Name:                 "SQLite",
		Category:             "action",
		Description:          "Query a local SQLite database",
		Icon:                 "Database",
		Outputs:              []string{"main"},
		SupportedCredentials: []string{"sqliteConnection"},
		Properties:           Properties,
	}
}
