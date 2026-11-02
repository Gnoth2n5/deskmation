package postgres

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&PostgresNode{})
}

// PostgresNode thực thi truy vấn trên cơ sở dữ liệu PostgreSQL
type PostgresNode struct{}

func (n *PostgresNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.postgres",
		Name:        "PostgreSQL",
		Category:    "action",
		Description: "Truy vấn cơ sở dữ liệu PostgreSQL",
		Icon:        "Database",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

