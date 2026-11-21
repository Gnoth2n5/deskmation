package core

import (
	"context"
	"fmt"
	"slices"
)

type workflowStackKey struct{}

func workflowContext(ctx context.Context, id string) (context.Context, error) {
	stack, _ := ctx.Value(workflowStackKey{}).([]string)
	if slices.Contains(stack, id) || len(stack) >= 16 {
		return ctx, fmt.Errorf("A workflow call repeats a workflow or exceeds the 16-level limit")
	}
	return context.WithValue(ctx, workflowStackKey{}, append(append([]string{}, stack...), id)), nil
}
