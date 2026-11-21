package executeworkflow

import (
	"context"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
)

func init() { node.Register(&ExecuteWorkflowNode{}) }

type ExecuteWorkflowNode struct{}

func (*ExecuteWorkflowNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.executeWorkflow", Name: "Execute Workflow", Category: "action", Icon: "Workflow", Description: "Run a saved workflow with the input items. Wait for its result.", Outputs: []string{"main"}, Properties: []model.PropertyDefinition{{Name: "workflowId", DisplayName: "Workflow ID", Type: "workflow", Required: true, Description: "Select a saved workflow with one Workflow Input Trigger"}}}
}
func (*ExecuteWorkflowNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil || execution.RunWorkflow == nil {
		return nil, fmt.Errorf("The workflow service is unavailable")
	}
	id, _ := current.Parameters["workflowId"].(string)
	id, err := expr.EvaluateString(id, model.Item{}, input, execution)
	if err != nil {
		return nil, err
	}
	result, err := execution.RunWorkflow(ctx, id, input)
	if result != nil {
		execution.SetSubExecutionID(current.ID, result.ExecutionID)
	}
	if err != nil {
		return nil, err
	}
	if result != nil && result.Status == "waiting" {
		return nil, &model.ChildWaitingError{ExecutionID: result.ExecutionID}
	}
	if result == nil || result.Status != "success" {
		if result != nil {
			return nil, &model.NodeErrorData{Message: "The child workflow failed: " + result.Error, Data: map[string]interface{}{"executionId": result.ExecutionID}}
		}
		return nil, fmt.Errorf("The child workflow returned no result")
	}
	if result.Error != "" {
		execution.AppendNodeLog(current.ID, result.Error)
	}
	return [][]model.Item{result.OutputData}, nil
}
