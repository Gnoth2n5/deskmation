package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
	"fmt"
	"github.com/tiendc/go-deepcopy"
	"maps"
	"reflect"
	"time"
)

func (s *Service) RunWorkflow(wf *model.Workflow) (*model.ExecutionResult, error) {
	if wf == nil {
		return nil, fmt.Errorf("Workflow is required")
	}
	return s.run(wf, core.RunOptions{Manual: true}, wf.ID, nil)
}

func (s *Service) RunWorkflowWithRequest(wf *model.Workflow, requestID string) (*model.ExecutionResult, error) {
	return s.run(wf, core.RunOptions{Manual: true}, requestID, nil)
}

func (s *Service) RunNode(request model.NodeExecutionRequest) (*model.ExecutionResult, error) {
	if request.NodeID == "" || request.Workflow == nil {
		return nil, fmt.Errorf("Select a node to execute")
	}
	s.mu.Lock()
	cached := s.lastExecution
	cachedSignature := s.inputSignatures[request.NodeID]
	cachedOutputSignatures := maps.Clone(s.outputSignatures)
	if request.SourceExecutionID == "" {
		cached = nil
	}
	s.mu.Unlock()
	if request.SourceExecutionID != "" {
		if cached == nil || cached.ExecutionID != request.SourceExecutionID || cached.WorkflowID != request.Workflow.ID {
			return nil, fmt.Errorf("Run previous nodes to refresh the execution data")
		}
		if !request.RunPrevious {
			signatures, _, err := s.engine.ExecutionSignatures(request.Workflow)
			if err != nil {
				return nil, err
			}
			if signature, exists := signatures[request.NodeID]; !exists || signature != cachedSignature {
				return nil, fmt.Errorf("Run previous nodes to refresh this node's input")
			}
		}

		request.PreviousOutputs = map[string][][]model.Item{}
		_, outputSignatures, err := s.engine.ExecutionSignatures(request.Workflow)
		if err != nil {
			return nil, err
		}
		reusable := map[string]bool{}
		var canReuse func(string) bool
		canReuse = func(id string) bool {
			if valid, checked := reusable[id]; checked {
				return valid
			}
			result, exists := cached.NodeResults[id]
			if !exists || result.Status != "success" || cachedOutputSignatures[id] != outputSignatures[id] {
				reusable[id] = false
				return false
			}
			for _, source := range result.InputSources {
				output := cached.NodeResults[source.NodeID].Data
				if !canReuse(source.NodeID) || source.OutputIndex < 0 || source.OutputIndex >= len(output) || !reflect.DeepEqual(source.Data, output[source.OutputIndex]) {
					reusable[id] = false
					return false
				}
			}
			reusable[id] = true
			return true
		}
		for _, current := range request.Workflow.Nodes {
			if result, exists := cached.NodeResults[current.ID]; exists && canReuse(current.ID) {
				request.PreviousOutputs[current.ID] = result.Data
			}
		}
		if !request.RunPrevious {
			previous, exists := cached.NodeResults[request.NodeID]
			if !exists {
				return nil, fmt.Errorf("Run previous nodes to load this node's input")
			}
			for _, source := range previous.InputSources {
				output := cached.NodeResults[source.NodeID].Data
				if source.OutputIndex >= len(output) || !reflect.DeepEqual(source.Data, output[source.OutputIndex]) {
					return nil, fmt.Errorf("Run previous nodes to refresh this node's input")
				}
			}
			request.InputData, request.InputSources = previous.InputData, previous.InputSources
		}
	}
	var runs map[string][][][]model.Item
	if cached != nil {
		runs = cached.RunOutputs
	}
	result, err := s.run(request.Workflow, core.RunOptions{NodeID: request.NodeID, InputData: request.InputData, PreviousOnly: request.RunPrevious, Manual: true, SeedOutputs: request.PreviousOutputs, SeedRuns: runs, InputSources: request.InputSources}, request.RequestID, cached)
	return result, err
}

func (s *Service) run(wf *model.Workflow, options core.RunOptions, requestID string, prior *model.ExecutionResult) (*model.ExecutionResult, error) {
	s.mu.Lock()
	notify := s.onNode
	s.mu.Unlock()
	options.OnNode = func(result model.NodeExecutionResult) {
		if notify != nil {
			notify(requestID, result)
		}
	}

	return s.execute(wf, prior, func(ctx context.Context) (*model.ExecutionResult, error) {
		return s.runEngine(ctx, wf, options)
	})
}

func (s *Service) ListenForTrigger(request model.NodeExecutionRequest, listen func(context.Context, *model.Workflow, string) ([]model.Item, error)) (*model.ExecutionResult, error) {
	if _, _, err := s.engine.ExecutionSignatures(request.Workflow); err != nil {
		return nil, err
	}
	return s.execute(request.Workflow, nil, func(ctx context.Context) (*model.ExecutionResult, error) {
		s.mu.Lock()
		notify := s.onNode
		s.mu.Unlock()
		if notify != nil {
			notify(request.RequestID, model.NodeExecutionResult{NodeID: request.NodeID, Status: "waiting"})
		}

		items, err := listen(ctx, request.Workflow, request.NodeID)
		if err != nil {
			status := "error"
			if ctx.Err() != nil {
				status = "cancelled"
			}
			return &model.ExecutionResult{ExecutionID: fmt.Sprintf("exec_%d", time.Now().UnixNano()), WorkflowID: request.Workflow.ID, Status: status, Error: err.Error(), StartedAt: time.Now(), FinishedAt: time.Now(), NodeResults: map[string]model.NodeExecutionResult{request.NodeID: {NodeID: request.NodeID, Status: status, Error: err.Error(), InputData: []model.Item{}}}}, nil
		}
		return s.runEngine(ctx, request.Workflow, core.RunOptions{NodeID: request.NodeID, TriggerData: items, Manual: true})
	})
}

func (s *Service) execute(wf *model.Workflow, prior *model.ExecutionResult, action func(context.Context) (*model.ExecutionResult, error)) (*model.ExecutionResult, error) {
	if wf == nil {
		return nil, fmt.Errorf("Workflow is required")
	}
	var snapshot *model.Workflow
	if err := deepcopy.Copy(&snapshot, wf); err != nil {
		return nil, fmt.Errorf("Workflow data could not be copied: %w", err)
	}
	runCtx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	s.mu.Lock()
	if s.activeCancel != nil || s.closing {
		s.mu.Unlock()
		cancel()
		return nil, fmt.Errorf("An execution is already running")
	}
	s.activeCancel = cancel
	s.wg.Add(1)
	s.mu.Unlock()
	defer func() { cancel(); s.mu.Lock(); s.activeCancel = nil; s.mu.Unlock(); s.wg.Done() }()
	result, err := action(runCtx)
	if result == nil {
		return nil, err
	}
	s.mu.Lock()
	cache := *result
	cache.NodeResults = map[string]model.NodeExecutionResult{}
	if prior != nil {
		for id, value := range prior.NodeResults {
			cache.NodeResults[id] = value
		}
	}
	for id, value := range result.NodeResults {
		cache.NodeResults[id] = value
	}
	s.lastExecution = &cache
	if prior == nil {
		s.inputSignatures = map[string]string{}
		s.outputSignatures = map[string]string{}
	}
	signatures, outputSignatures, _ := s.engine.ExecutionSignatures(snapshot)
	for id := range result.NodeResults {
		s.inputSignatures[id] = signatures[id]
		if result.NodeResults[id].Status != "ready" {
			s.outputSignatures[id] = outputSignatures[id]
		}
	}
	s.mu.Unlock()
	s.Record(result)
	return result, nil
}

func (s *Service) CancelExecution() error {
	s.mu.Lock()
	if s.activeCancel != nil {
		s.activeCancel()
		s.mu.Unlock()
		return nil
	}
	id := ""
	if s.lastExecution != nil {
		if cancel := s.resuming[s.lastExecution.ExecutionID]; cancel != nil {
			cancel()
			s.mu.Unlock()
			return nil
		}
	}
	if s.lastExecution != nil && s.lastExecution.Status == "waiting" {
		id = s.lastExecution.ExecutionID
	}
	s.mu.Unlock()
	if id != "" {
		return s.CancelSavedExecution(id)
	}
	return fmt.Errorf("No workflow is running")
}
