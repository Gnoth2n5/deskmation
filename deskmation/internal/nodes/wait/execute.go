package wait

import (
	"context"
	"time"

	"deskmation/internal/model"
)

// Execute tạm dừng workflow an toàn
func (n *WaitNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	amount := 5.0
	switch v := node.Parameters["amount"].(type) {
	case float64:
		amount = v
	case int:
		amount = float64(v)
	}

	unit, _ := node.Parameters["unit"].(string)

	var duration time.Duration
	switch unit {
	case "milliseconds":
		duration = time.Duration(amount) * time.Millisecond
	case "minutes":
		duration = time.Duration(amount * float64(time.Minute))
	default:
		duration = time.Duration(amount * float64(time.Second))
	}

	if duration <= 0 {
		return [][]model.Item{inputItems}, nil
	}

	select {
	case <-time.After(duration):
		return [][]model.Item{inputItems}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

