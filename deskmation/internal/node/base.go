package node

import (
	"context"
	"deskmation/internal/model"
)

// NodeDescriptor thông tin mô tả node để hiển thị trên UI palette và render form động
type NodeDescriptor struct {
	Type                 string                     `json:"type"`
	Name                 string                     `json:"name"`
	Category             string                     `json:"category"` // "trigger", "action", "logic"
	Description          string                     `json:"description"`
	Icon                 string                     `json:"icon"`
	Outputs              []string                   `json:"outputs"` // Tên các cổng ra, vd: ["main"] hoặc ["true", "false"]
	Inputs               []string                   `json:"inputs,omitempty"`
	SupportedCredentials []string                   `json:"supportedCredentials"` // Danh sách credential types hỗ trợ, vd: ["httpBearerAuth", "httpHeaderAuth"]
	DefaultVersion       int                        `json:"defaultVersion,omitempty"`
	Properties           []model.PropertyDefinition `json:"properties"` // Schema định nghĩa tham số cho Form động
}

// NodeHandler interface bắt buộc cho mọi node trong Deskmation
// Execute trả về mảng 2 chiều [][]model.Item, mỗi phần tử là dữ liệu của 1 cổng ra
type NodeHandler interface {
	Descriptor() NodeDescriptor
	Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error)
}

// ToInt chuyển đổi giá trị số (int, float64, int64) sang int an toàn với giá trị mặc định
func ToInt(v interface{}, defaultVal int) int {
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	case int64:
		return int(val)
	default:
		return defaultVal
	}
}
