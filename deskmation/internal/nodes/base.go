package nodes

import (
	"context"
	"deskmation/internal/model"
)

// NodeDescriptor thông tin mô tả node để hiển thị trên UI palette
type NodeDescriptor struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	Category    string `json:"category"` // "trigger", "action", "logic"
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// NodeHandler interface bắt buộc cho mọi node trong Deskmation
type NodeHandler interface {
	Descriptor() NodeDescriptor
	Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([]model.Item, error)
}
