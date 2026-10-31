package nodes

import (
	"context"
	"deskmation/internal/model"
	"time"
)

type ScheduleTriggerNode struct{}

func init() {
	DefaultRegistry().Register(&ScheduleTriggerNode{})
}

func (n *ScheduleTriggerNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.scheduleTrigger",
		Name:        "Schedule Trigger",
		Category:    "trigger",
		Description: "Kích hoạt workflow định kỳ theo khoảng thời gian hoặc biểu thức Cron",
		Icon:        "clock",
		Outputs:     []string{"main"},
	}
}

func (n *ScheduleTriggerNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	cronExpr, _ := node.Parameters["cronExpression"].(string)
	if cronExpr == "" {
		cronExpr = "0 * * * *" // Mặc định mỗi giờ
	}

	return [][]model.Item{
		{
			{
				JSON: map[string]interface{}{
					"timestamp":      time.Now().Format(time.RFC3339),
					"cronExpression": cronExpr,
					"triggeredBy":    "schedule",
				},
			},
		},
	}, nil
}
