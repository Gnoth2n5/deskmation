package localfiletrigger

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&LocalFileTriggerNode{})
}

// LocalFileTriggerNode kích hoạt workflow khi có sự kiện tệp tin trong thư mục
type LocalFileTriggerNode struct{}

func (n *LocalFileTriggerNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.localFileTrigger",
		Name:        "Local File Trigger",
		Category:    "trigger",
		Description: "Tự động kích hoạt khi có tệp tin được tạo, sửa, đổi tên hoặc xóa trong thư mục",
		Icon:        "FolderSync",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}

