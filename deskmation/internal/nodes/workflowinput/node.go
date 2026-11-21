package workflowinput

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
)

func init() { node.Register(&WorkflowInputNode{}) }

type WorkflowInputNode struct{}

func (*WorkflowInputNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.workflowInputTrigger", Name: "Workflow Input Trigger", Category: "trigger", Icon: "Play", Description: "Receive input from an Execute Workflow node", Outputs: []string{"main"}, Properties: []model.PropertyDefinition{}}
}
func (*WorkflowInputNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil || execution.TriggerData == nil {
		return nil, fmt.Errorf("Call this workflow from an Execute Workflow node")
	}
	return [][]model.Item{execution.TriggerData}, nil
}
