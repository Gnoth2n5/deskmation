package manualtrigger

import (
	"context"
	"time"

	"deskmation/internal/model"
)

// Execute trả về dữ liệu khởi đầu cho workflow
func (n *ManualTriggerNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	initialData := model.Item{
		JSON: map[string]interface{}{
			"timestamp": time.Now().Format(time.RFC3339),
			"triggered": true,
		},
	}
	return [][]model.Item{{initialData}}, nil
}
