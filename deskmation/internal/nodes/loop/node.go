package loop

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
)

func init() { node.Register(&LoopNode{}) }

type LoopNode struct{}

func (*LoopNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.loop", Name: "Loop Over Items", Category: "logic", Icon: "Repeat", Description: "Run the loop branch in batches. Connect its final output back to this node. Done emits the collected results.", Outputs: []string{"done", "loop"}, Properties: []model.PropertyDefinition{
		{Name: "batchSize", DisplayName: "Batch size", Type: "number", Default: 1},
		{Name: "maxIterations", DisplayName: "Maximum iterations", Type: "number", Default: 1000},
		{Name: "reset", DisplayName: "Reset with returned items", Type: "boolean", Default: false, Description: "Use the returned items as the next input when this value is true. An empty return ends the loop."},
	}}
}
func Limits(current model.Node, total int) (int, int, error) {
	size := node.ToInt(current.Parameters["batchSize"], 1)
	limit := node.ToInt(current.Parameters["maxIterations"], 1000)
	if size < 1 || limit < 1 || limit > 10000 {
		return 0, 0, fmt.Errorf("Batch size must be positive. Maximum iterations must be from 1 to 10,000")
	}
	count := total / size
	if total%size != 0 {
		count++
	}
	if count > limit {
		return 0, 0, fmt.Errorf("The input needs %d iterations. Increase the batch size or maximum iterations", count)
	}
	return size, count, nil
}
func (*LoopNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	size, _, err := Limits(*current, len(input))
	if err != nil {
		return nil, err
	}
	return [][]model.Item{{}, input[:min(size, len(input))]}, nil
}
