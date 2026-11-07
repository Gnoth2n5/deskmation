package filesystem

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&FileSystemNode{})
}

// FileSystemNode đọc, ghi, thêm nội dung tệp tin cục bộ
type FileSystemNode struct{}

func (n *FileSystemNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.fileSystem",
		Name:        "File System",
		Category:    "action",
		Description: "Read, write, copy, list, or delete local files",
		Icon:        "HardDrive",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}
