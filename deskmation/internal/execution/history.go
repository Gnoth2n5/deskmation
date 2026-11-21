package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"fmt"
	"time"
)

type historyReader interface {
	GetExecution(string) (*model.ExecutionResult, error)
}

func (s *Service) LoadExecution(id string) (*model.ExecutionResult, error) {
	store, ok := s.storage.(historyReader)
	if !ok {
		return nil, fmt.Errorf("Execution history is unavailable")
	}
	result, err := store.GetExecution(id)
	if err != nil {
		return nil, err
	}
	if result.Workflow == nil {
		return nil, fmt.Errorf("This execution has no workflow snapshot. Run the saved workflow to create one")
	}
	inputs, outputs, err := s.engine.ExecutionSignatures(result.Workflow)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeCancel != nil {
		return nil, fmt.Errorf("Stop the current execution before loading another")
	}
	s.lastExecution = result
	s.inputSignatures = inputs
	s.outputSignatures = outputs
	return result, nil
}

func (s *Service) RetryExecution(id string, useCurrent bool, requestID string) (*model.ExecutionResult, error) {
	store, ok := s.storage.(historyReader)
	if !ok {
		return nil, fmt.Errorf("Execution history is unavailable")
	}
	previous, err := store.GetExecution(id)
	if err != nil {
		return nil, err
	}
	if previous.Status == "running" || previous.Status == "waiting" {
		return nil, fmt.Errorf("Stop or resume this execution before retrying")
	}
	wf := previous.Workflow
	if useCurrent {
		wf, err = s.storage.GetWorkflow(previous.WorkflowID)
		if !previous.Manual {
			if published, ok := s.storage.(interface {
				GetPublishedWorkflow(string) (*model.Workflow, error)
			}); ok {
				wf, err = published.GetPublishedWorkflow(previous.WorkflowID)
			}
		}
		if err != nil {
			return nil, err
		}
	}
	if wf == nil {
		return nil, fmt.Errorf("This execution has no workflow snapshot. Select the current workflow to retry")
	}
	options := core.RunOptions{Manual: previous.Manual, TriggerID: previous.TriggerID, TriggerData: previous.TriggerData, RetryOf: previous.ExecutionID, NodeID: previous.NodeID, PreviousOnly: previous.PreviousOnly}
	if previous.NodeID != "" && !previous.PreviousOnly {
		record := previous.NodeResults[previous.NodeID]
		options.InputData = record.InputData
		options.InputSources = record.InputSources
		options.SeedRuns = previous.RunOutputs
		options.SeedOutputs = map[string][][]model.Item{}
		for id, runs := range previous.RunOutputs {
			if len(runs) > 0 {
				options.SeedOutputs[id] = runs[len(runs)-1]
			}
		}
	}
	return s.run(wf, options, requestID, nil)
}

type ExpressionPreviewRequest struct {
	InputSources []model.InputSource         `json:"inputSources,omitempty"`
	ExecutionID  string                      `json:"executionId,omitempty"`
	Manual       bool                        `json:"manual,omitempty"`
	ResumeURL    string                      `json:"resumeUrl,omitempty"`
	Expression   string                      `json:"expression"`
	Workflow     *model.Workflow             `json:"workflow"`
	NodeID       string                      `json:"nodeId"`
	ItemIndex    int                         `json:"itemIndex"`
	Items        []model.Item                `json:"items"`
	Outputs      map[string][][]model.Item   `json:"outputs"`
	RunOutputs   map[string][][][]model.Item `json:"runOutputs"`
}

type ExpressionPreview struct {
	Value interface{} `json:"value"`
	Error string      `json:"error,omitempty"`
}

func (s *Service) PreviewExpression(request ExpressionPreviewRequest) ExpressionPreview {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	execution := model.NewExecutionContext(request.Workflow)
	execution.Context = ctx
	execution.CurrentNodeID = request.NodeID
	execution.Manual = request.Manual
	execution.ExecutionID = request.ExecutionID
	execution.ResumeURL = request.ResumeURL
	grouped := map[int][]model.Item{0: request.Items}
	if len(request.InputSources) > 0 {
		grouped = map[int][]model.Item{}
		offset := 0
		for _, source := range request.InputSources {
			end := offset + len(source.Data)
			if end > len(request.Items) {
				return ExpressionPreview{Error: "Input sources do not match the preview items"}
			}
			grouped[source.InputIndex] = append(grouped[source.InputIndex], request.Items[offset:end]...)
			offset = end
		}
		if offset != len(request.Items) {
			return ExpressionPreview{Error: "Input sources do not match the preview items"}
		}
	}
	if request.Workflow != nil {
		for _, n := range request.Workflow.Nodes {
			if n.ID == request.NodeID && n.Type != "deskmation.merge" {
				grouped[0] = request.Items
			}
		}
	}
	execution.SetNodeInputs(request.NodeID, grouped)
	for id, outputs := range request.Outputs {
		execution.SetNodeOutput(id, outputs)
	}
	for id, runs := range request.RunOutputs {
		execution.RunOutputs[id] = runs
	}
	item := model.Item{}
	if len(request.Items) > 0 {
		if request.ItemIndex < 0 || request.ItemIndex >= len(request.Items) {
			return ExpressionPreview{Error: "Select an available input item"}
		}
		item = request.Items[request.ItemIndex]
	}
	value, err := expr.EvaluateValue(request.Expression, item, request.Items, execution)
	if err != nil {
		return ExpressionPreview{Error: err.Error()}
	}
	return ExpressionPreview{Value: value}
}
