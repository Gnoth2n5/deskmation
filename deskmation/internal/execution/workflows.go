package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
	"fmt"
)

func (s *Service) RunChild(ctx context.Context, id string, input []model.Item, manual bool, parent string) (*model.ExecutionResult, error) {
	if s.storage == nil {
		return nil, fmt.Errorf("The workflow service is unavailable")
	}
	wf, err := s.storage.GetWorkflow(id)
	if !manual {
		if published, ok := s.storage.(interface {
			GetPublishedWorkflow(string) (*model.Workflow, error)
		}); ok {
			wf, err = published.GetPublishedWorkflow(id)
		}
	}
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
	result, err := s.runEngine(ctx, wf, core.RunOptions{TriggerID: trigger, TriggerData: input, Manual: manual, ParentExecutionID: parent})
	s.Record(result)
	if err == nil && result != nil && result.Status == "success" {
		err = s.translateChildOutputs(result)
	}
	return result, err
}

func (s *Service) RunErrorWorkflow(ctx context.Context, wf *model.Workflow, failed *model.ExecutionResult) (*model.ExecutionResult, error) {
	if wf == nil || failed == nil || failed.Status != "error" || ctx.Err() != nil {
		return nil, nil
	}
	id, _ := wf.Settings["errorWorkflowId"].(string)
	if id == "" {
		return nil, nil
	}
	if s.storage == nil {
		return nil, fmt.Errorf("The error workflow service is unavailable")
	}
	target, err := s.storage.GetWorkflow(id)
	if published, ok := s.storage.(interface {
		GetPublishedWorkflow(string) (*model.Workflow, error)
	}); ok {
		target, err = published.GetPublishedWorkflow(id)
	}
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
	return s.runEngine(ctx, target, core.RunOptions{TriggerID: trigger, TriggerData: data, ParentExecutionID: failed.ExecutionID})
}
