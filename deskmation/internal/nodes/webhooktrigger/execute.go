package webhooktrigger

import (
	"context"
	"time"

	"deskmation/internal/model"
)

// Execute trả về dữ liệu mẫu hoặc payload webhook đã nhận được
func (n *WebhookTriggerNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	if execCtx != nil && len(execCtx.TriggerData) > 0 {
		return [][]model.Item{execCtx.TriggerData}, nil
	}

	path, _ := node.Parameters["path"].(string)
	method, _ := node.Parameters["httpMethod"].(string)

	item := model.Item{
		JSON: map[string]interface{}{
			"headers": map[string]interface{}{
				"host":         "localhost:5678",
				"content-type": "application/json",
				"user-agent":   "WebhookSender/1.0",
			},
			"body": map[string]interface{}{
				"event":   "test_webhook_event",
				"payload": "Sample incoming webhook payload",
			},
			"query":     map[string]interface{}{},
			"path":      path,
			"method":    method,
			"timestamp": time.Now().Format(time.RFC3339),
		},
	}
	return [][]model.Item{{item}}, nil
}
