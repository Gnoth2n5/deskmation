package wait

import (
	"context"
	"deskmation/internal/expr"
	"fmt"
	"math"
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

	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 {
		return nil, fmt.Errorf("Wait amount must be a finite nonnegative number")
	}
	unit, _ := node.Parameters["unit"].(string)

	var duration time.Duration
	switch unit {
	case "milliseconds":
		duration = time.Duration(amount * float64(time.Millisecond))
	case "minutes":
		duration = time.Duration(amount * float64(time.Minute))
	default:
		duration = time.Duration(amount * float64(time.Second))
	}

	mode, _ := node.Parameters["mode"].(string)
	if mode == "until" {
		value, _ := node.Parameters["dateTime"].(string)
		var item model.Item
		if len(inputItems) > 0 {
			item = inputItems[0]
		}
		value, err := expr.EvaluateString(value, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
		target, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return nil, fmt.Errorf("Wait until requires an ISO date with a timezone")
		}
		duration = time.Until(target)
	}
	if deadline, ok := ctx.Deadline(); ok && duration > time.Until(deadline) {
		return nil, fmt.Errorf("Wait exceeds the current execution time limit")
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
