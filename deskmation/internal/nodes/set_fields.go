package nodes

import (
	"context"
	"deskmation/internal/model"
)

type SetFieldsNode struct{}

func init() {
	DefaultRegistry().Register(&SetFieldsNode{})
}

func (n *SetFieldsNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.setFields",
		Name:        "Edit Fields (Set)",
		Category:    "action",
		Description: "Thêm, chỉnh sửa hoặc gán các trường dữ liệu JSON cho item",
		Icon:        "edit",
		Outputs:     []string{"main"},
	}
}

func (n *SetFieldsNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	outputItems := make([]model.Item, 0, len(inputItems))

	// Lấy danh sách fields cần gán từ parameters
	fieldsToSet, _ := node.Parameters["fields"].(map[string]interface{})
	keepExisting, ok := node.Parameters["keepExisting"].(bool)
	if !ok {
		keepExisting = true // Mặc định giữ lại các trường cũ như n8n
	}

	// Nếu không có input items nào (khởi đầu luồng), tạo 1 item rỗng
	if len(inputItems) == 0 {
		inputItems = []model.Item{{JSON: make(map[string]interface{})}}
	}

	for _, item := range inputItems {
		newJSON := make(map[string]interface{})

		if keepExisting && item.JSON != nil {
			for k, v := range item.JSON {
				newJSON[k] = v
			}
		}

		if fieldsToSet != nil {
			for k, v := range fieldsToSet {
				newJSON[k] = v
			}
		}

		outputItems = append(outputItems, model.Item{
			JSON:   newJSON,
			Binary: item.Binary,
		})
	}

	return [][]model.Item{outputItems}, nil
}
