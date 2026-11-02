package spreadsheet

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&SpreadsheetNode{})
}

// SpreadsheetNode đọc và ghi tệp bảng tính Excel (.xlsx) và CSV
type SpreadsheetNode struct{}

func (n *SpreadsheetNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.spreadsheet",
		Name:        "Spreadsheet File",
		Category:    "action",
		Description: "Đọc và ghi tệp bảng tính Excel (.xlsx) và CSV siêu tốc",
		Icon:        "FileSpreadsheet",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

