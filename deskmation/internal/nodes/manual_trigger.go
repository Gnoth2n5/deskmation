package nodes

import (
	"context"
	"deskmation/internal/model"
	"time"
)

type ManualTriggerNode struct{}

func init() {
	DefaultRegistry().Register(&ManualTriggerNode{})
}

func (n *ManualTriggerNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.manualTrigger",
		Name:        "Manual Trigger",
		Category:    "trigger",
		Description: "Bắt đầu workflow thủ công khi người dùng bấm nút Run",
		Icon:        "play",
		Outputs:     []string{"main"},
	}
}

func (n *ManualTriggerNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	return [][]model.Item{
		{
			{
				JSON: map[string]interface{}{
					"timestamp": time.Now().Format(time.RFC3339),
					"triggered": true,
				},
			},
		},
	}, nil
}
