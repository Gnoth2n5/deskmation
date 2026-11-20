package core

import (
	"context"
	"deskmation/internal/model"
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

func (e *Engine) executeWorkflow(ctx context.Context, id string, input []model.Item, manual bool, parent string) (*model.ExecutionResult, error) {
	if e.workflowStore == nil {
		return nil, fmt.Errorf("The workflow service is unavailable")
	}
	wf, err := e.workflowStore.GetWorkflow(id)
	if err != nil {
		return nil, err
	}
	if wf == nil {
		return nil, fmt.Errorf("Select a saved workflow")
	}
	trigger := ""
	for _, current := range wf.Nodes {
		if current.Type == "deskmation.workflowInputTrigger" && !current.Disabled {
			if trigger != "" {
				return nil, fmt.Errorf("A child workflow must have one Workflow Input Trigger")
			}
			trigger = current.ID
		}
	}
	if trigger == "" {
		return nil, fmt.Errorf("Add a Workflow Input Trigger to the child workflow")
	}
	if input == nil {
		input = []model.Item{}
	}
	result, err := e.Run(ctx, wf, RunOptions{TriggerID: trigger, TriggerData: input, Manual: manual, ParentExecutionID: parent})
	if result != nil {
		if saveErr := e.workflowStore.SaveExecution(result); saveErr != nil {
			result.Error += " Execution history could not be saved: " + saveErr.Error()
		}
	}
	return result, err
}

func (e *Engine) RunErrorWorkflow(ctx context.Context, wf *model.Workflow, failed *model.ExecutionResult) (*model.ExecutionResult, error) {
	if wf == nil || failed == nil || failed.Status != "error" || ctx.Err() != nil {
		return nil, nil
	}
	id, _ := wf.Settings["errorWorkflowId"].(string)
	if id == "" {
		return nil, nil
	}
	if e.workflowStore == nil {
		return nil, fmt.Errorf("The error workflow service is unavailable")
	}
	target, err := e.workflowStore.GetWorkflow(id)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, fmt.Errorf("Select a saved error workflow")
	}
	trigger := ""
	for _, current := range target.Nodes {
		if current.Type == "deskmation.errorTrigger" && !current.Disabled {
			if trigger != "" {
				return nil, fmt.Errorf("Select a workflow with one Error Trigger")
			}
			trigger = current.ID
		}
	}
	if trigger == "" {
		return nil, fmt.Errorf("Add an Error Trigger to the selected error workflow")
	}
	errorData := map[string]interface{}{"message": failed.Error}
	for _, current := range wf.Nodes {
		if record, exists := failed.NodeResults[current.ID]; exists && record.Status == "error" {
			errorData["nodeId"] = current.ID
			errorData["nodeName"] = current.Name
			errorData["details"] = record.ErrorData
			break
		}
	}
	data := []model.Item{{JSON: map[string]interface{}{"workflow": map[string]interface{}{"id": wf.ID, "name": wf.Name}, "execution": map[string]interface{}{"id": failed.ExecutionID, "status": failed.Status}, "error": errorData}}}
	return e.Run(ctx, target, RunOptions{TriggerID: trigger, TriggerData: data, ParentExecutionID: failed.ExecutionID})
}
