package localfiletrigger

import (
	"context"
	"path/filepath"
	"time"

	"deskmation/internal/model"
)

// Execute trả về dữ liệu trigger khi kích hoạt
func (n *LocalFileTriggerNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	if execCtx != nil && len(execCtx.TriggerData) > 0 {
		return [][]model.Item{execCtx.TriggerData}, nil
	}

	folderPath, _ := node.Parameters["folderPath"].(string)
	now := time.Now()
	item := model.Item{
		JSON: map[string]interface{}{
			"event":         "manual_test",
			"filePath":      folderPath,
			"fileName":      filepath.Base(folderPath),
			"fileExtension": filepath.Ext(folderPath),
			"fileSize":      0,
			"timestamp":     now.Format(time.RFC3339),
		},
	}
	return [][]model.Item{{item}}, nil
}

