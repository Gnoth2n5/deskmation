package nodes

import (
	"context"
	"deskmation/internal/model"
	"time"
)

type WebhookTriggerNode struct{}

func init() {
	DefaultRegistry().Register(&WebhookTriggerNode{})
}

func (n *WebhookTriggerNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.webhookTrigger",
		Name:        "Webhook Trigger",
		Category:    "trigger",
		Description: "Lắng nghe HTTP request gửi đến cổng cục bộ để kích hoạt workflow",
		Icon:        "radio",
		Outputs:     []string{"main"},
	}
}

func (n *WebhookTriggerNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	method, _ := node.Parameters["httpMethod"].(string)
	if method == "" {
		method = "POST"
	}

	path, _ := node.Parameters["path"].(string)
	if path == "" {
		path = "/webhook"
	}

	// Nếu chạy thủ công hoặc test workflow, tạo mock webhook payload
	return [][]model.Item{
		{
			{
				JSON: map[string]interface{}{
					"timestamp": time.Now().Format(time.RFC3339),
					"method":    method,
					"path":      path,
					"headers": map[string]interface{}{
						"user-agent": "Deskmation/1.0",
						"host":       "localhost:5678",
					},
					"query": map[string]interface{}{},
					"body": map[string]interface{}{
						"message": "Webhook payload received",
						"source":  "local",
					},
				},
			},
		},
	}, nil
}
