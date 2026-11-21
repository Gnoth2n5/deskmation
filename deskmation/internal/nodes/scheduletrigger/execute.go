package scheduletrigger

import (
	"context"
	"time"

	"deskmation/internal/model"
)

// Execute tạo payload thông tin thời điểm kích hoạt
func (n *ScheduleTriggerNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	if execCtx != nil && len(execCtx.TriggerData) > 0 {
		return [][]model.Item{execCtx.TriggerData}, nil
	}

	rule, _ := node.Parameters["rule"].(string)
	cronExpr, _ := node.Parameters["cronExpression"].(string)
	var settings map[string]interface{}
	if execCtx != nil {
		settings = execCtx.Workflow.Settings
	}
	schedule, expression, err := ParseSchedule(*node, settings)
	if err != nil {
		return nil, err
	}
	cronExpr = expression

	now := time.Now()
	item := model.Item{
		JSON: map[string]interface{}{
			"timestamp":      now.Format(time.RFC3339),
			"rule":           rule,
			"cronExpression": cronExpr,
			"unix":           now.Unix(),
			"nextExecution":  schedule.Next(now).Format(time.RFC3339),
		},
	}
	return [][]model.Item{{item}}, nil
}
