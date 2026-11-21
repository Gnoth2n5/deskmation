package errortrigger

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
)

func init() { node.Register(&ErrorTriggerNode{}) }

type ErrorTriggerNode struct{}

func (*ErrorTriggerNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.errorTrigger", Name: "Error Trigger", Category: "trigger", Icon: "AlertOctagon", Description: "Receive failure details from a workflow that selects this error workflow", Outputs: []string{"main"}, Properties: []model.PropertyDefinition{}}
}
func (*ErrorTriggerNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil || len(execution.TriggerData) == 0 {
		return nil, fmt.Errorf("Select this workflow as the error workflow of an automatic workflow")
	}
	return [][]model.Item{execution.TriggerData}, nil
}
