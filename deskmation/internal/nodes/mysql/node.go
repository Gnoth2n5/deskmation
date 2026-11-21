package mysql

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&MySQLNode{})
}

// MySQLNode thực thi truy vấn trên cơ sở dữ liệu MySQL / MariaDB
type MySQLNode struct{}

func (n *MySQLNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:                 "deskmation.mysql",
		Name:                 "MySQL",
		Category:             "action",
		Description:          "Query a MySQL or MariaDB database",
		Icon:                 "Database",
		Outputs:              []string{"main"},
		Properties:           Properties,
		SupportedCredentials: []string{"mysqlAuth"},
	}
}
