package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
	"encoding/json"
	"fmt"
	"time"
)

type checkpointStore interface {
	Store
	historyReader
	ListWaitingExecutions() ([]*model.ExecutionResult, error)
	GetWaitingByToken(string) (*model.ExecutionResult, error)
	ClaimWaitingExecution(string) (*model.ExecutionResult, error)
}

func (s *Service) SetResumeBaseURL(url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resumeBaseURL = url
}

func (s *Service) runEngine(ctx context.Context, wf *model.Workflow, options core.RunOptions) (*model.ExecutionResult, error) {
	if _, ok := s.storage.(checkpointStore); ok {
		options.Durable = true
		s.mu.Lock()
		options.ResumeBaseURL = s.resumeBaseURL
		s.mu.Unlock()
		options.OnStart = s.storage.SaveExecution
	}
	return s.runState(ctx, wf, options)
}

func (s *Service) Start(ctx context.Context) error {
	s.mu.Lock()
	started := s.stopCancel != nil
	s.mu.Unlock()
	if started {
		return nil
	}
	store, ok := s.storage.(checkpointStore)
	if !ok {
		return nil
	}
	if recovery, ok := store.(interface{ RecoverInterruptedExecutions() error }); ok {
		if err := recovery.RecoverInterruptedExecutions(); err != nil {
			return err
		}
	}
	if _, err := store.ListWaitingExecutions(); err != nil {
		return err
	}
	s.mu.Lock()
	if s.stopCancel != nil {
		s.mu.Unlock()
		return nil
	}
	s.closing = false
	background, cancel := context.WithCancel(ctx)
	s.background = background
	s.stopCancel = cancel
	s.wg.Add(1)
	s.mu.Unlock()
	go func() {
		defer s.wg.Done()
		lastPrune := time.Time{}
		timer := time.NewTimer(0)
		defer timer.Stop()
		for {
			if time.Since(lastPrune) > 24*time.Hour {
				if cleaner, ok := s.storage.(interface {
					PruneBinaryFiles(time.Duration) (int, error)
				}); ok {
					_, _ = cleaner.PruneBinaryFiles(7 * 24 * time.Hour)
				}
				lastPrune = time.Now()
			}
			delay := s.resumeDue(background, store)
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(delay)
			select {
			case <-background.Done():
				return
			case <-timer.C:
			case <-s.wake:
			}
		}
	}()
	return nil
}

func (s *Service) Stop(ctx context.Context) error {
	s.mu.Lock()
	s.closing = true
	if s.stopCancel != nil {
		s.stopCancel()
		s.stopCancel = nil
	}
	if s.activeCancel != nil {
		s.activeCancel()
	}
	for _, cancel := range s.resuming {
		cancel()
	}
	s.mu.Unlock()
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) resumeDue(ctx context.Context, store checkpointStore) time.Duration {
	delay := 30 * time.Second
	list, err := store.ListWaitingExecutions()
	if err != nil {
		return delay
	}
	for _, result := range list {
		if result.Checkpoint == nil || result.Checkpoint.Wait == nil {
			continue
		}
		waiting := result.Checkpoint.Wait
		ready := false
		var child *model.ExecutionResult
		switch waiting.Mode {
		case "interval", "until":
			ready = !waiting.Until.IsZero() && !time.Now().Before(waiting.Until)
			if !ready && !waiting.Until.IsZero() {
				delay = min(delay, max(time.Millisecond, time.Until(waiting.Until)))
			}
		case "child":
			child, err = store.GetExecution(waiting.ChildExecutionID)
			ready = err == nil && child.Status != "running" && child.Status != "waiting"
		}
		if ready {
			go func(id string, child *model.ExecutionResult) { _, _ = s.resume(ctx, id, nil, child) }(result.ExecutionID, child)
		}
	}
	return delay
}

func (s *Service) WaitingByToken(token string) (*model.ExecutionResult, error) {
	store, ok := s.storage.(checkpointStore)
	if !ok {
		return nil, fmt.Errorf("Waiting execution storage is unavailable")
	}
	return store.GetWaitingByToken(token)
}

func (s *Service) ResumeWithToken(ctx context.Context, token string, data []model.Item) (*model.ExecutionResult, error) {
	result, err := s.WaitingByToken(token)
	if err != nil {
		return nil, fmt.Errorf("This resume link is unavailable or was already used")
	}
	mode := result.Checkpoint.Wait.Mode
	if mode != "webhook" && mode != "form" {
		return nil, fmt.Errorf("This execution waits for another resume condition")
	}
	return s.resume(ctx, result.ExecutionID, data, nil)
}

func (s *Service) resume(ctx context.Context, id string, data []model.Item, child *model.ExecutionResult) (*model.ExecutionResult, error) {
	store, ok := s.storage.(checkpointStore)
	if !ok {
		return nil, fmt.Errorf("Waiting execution storage is unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	s.mu.Lock()
	if s.closing || s.resuming[id] != nil {
		s.mu.Unlock()
		cancel()
		return nil, fmt.Errorf("This execution is already running or the app is closing")
	}
	s.resuming[id] = cancel
	s.wg.Add(1)
	base := s.resumeBaseURL
	notify := s.onNode
	s.mu.Unlock()
	defer func() { cancel(); s.mu.Lock(); delete(s.resuming, id); s.mu.Unlock(); s.wg.Done() }()
	previous, err := store.ClaimWaitingExecution(id)
	if err != nil {
		return nil, err
	}
	if previous.Checkpoint.Wait.Mode == "child" && child != nil {
		if child.OutputData, err = s.engine.OutputItems(child); err == nil {
			err = s.translateChildOutputs(child)
		}
		if err != nil {
			child.Status = "error"
			child.Error = err.Error()
		}
	}
	options := core.RunOptions{Resume: previous, ResumeData: data, ResumeChild: child, ResumeBaseURL: base}
	options.OnNode = func(record model.NodeExecutionResult) {
		if notify != nil {
			notify(id, record)
		}
	}
	beforeState := []byte("{}")
	if stateStore, ok := s.storage.(stateStore); ok {
		current, _, loadErr := stateStore.LoadWorkflowState(previous.WorkflowID)
		if loadErr != nil {
			return nil, loadErr
		}
		beforeState, _ = json.Marshal(current)
	}
	result, err := s.engine.Run(ctx, previous.Workflow, options)
	if result != nil && result.Status == "success" {
		if store, ok := s.storage.(stateStore); ok {
			after, _ := json.Marshal(result.StaticData)
			if string(beforeState) != string(after) {
				if stateErr := store.SaveWorkflowState(result.WorkflowID, result.StaticData, result.StaticVersion); stateErr != nil {
					result.Status = "error"
					result.Error = stateErr.Error()
				}
			}
		}
	}
	if result == nil {
		previous.Status = "error"
		previous.Error = "Execution could not resume"
		previous.Checkpoint = nil
		previous.FinishedAt = time.Now()
		s.Record(previous)
		return nil, err
	}
	s.mu.Lock()
	completed := s.onCompleted
	s.mu.Unlock()
	if result.Status == "success" && completed != nil {
		if completionErr := completed(result); completionErr != nil {
			result.Status = "error"
			result.Error = "Execution completion could not be saved: " + completionErr.Error()
		}
	}
	s.Record(result)
	if !result.Manual && result.ParentExecutionID == "" && result.Status == "error" && ctx.Err() == nil {
		errorResult, errorErr := s.RunErrorWorkflow(ctx, result.Workflow, result)
		s.Record(errorResult)
		if errorErr != nil {
			result.Error += " Error workflow could not run: " + errorErr.Error()
		}
	}
	s.mu.Lock()
	if s.lastExecution != nil && s.lastExecution.ExecutionID == id {
		s.lastExecution = result
		s.inputSignatures, s.outputSignatures, _ = s.engine.ExecutionSignatures(result.Workflow)
	}
	s.mu.Unlock()
	return result, err
}

func (s *Service) CancelSavedExecution(id string) error {
	s.mu.Lock()
	if cancel := s.resuming[id]; cancel != nil {
		cancel()
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	store, ok := s.storage.(checkpointStore)
	if !ok {
		return fmt.Errorf("Waiting execution storage is unavailable")
	}
	result, err := store.ClaimWaitingExecution(id)
	if err != nil {
		return err
	}
	result.Status = "cancelled"
	result.Error = "Execution was cancelled"
	result.FinishedAt = time.Now()
	for node, record := range result.NodeResults {
		if record.Status == "waiting" {
			record.Status = "cancelled"
			record.Error = result.Error
			result.NodeResults[node] = record
		}
	}
	child := ""
	if result.Checkpoint != nil && result.Checkpoint.Wait != nil {
		child = result.Checkpoint.Wait.ChildExecutionID
	}
	result.Checkpoint = nil
	if err := store.SaveExecution(result); err != nil {
		return err
	}
	if child != "" {
		if err := s.CancelSavedExecution(child); err != nil {
			current, getErr := store.GetExecution(child)
			if getErr != nil || (current.Status == "waiting" || current.Status == "running") {
				return err
			}
		}
	}
	s.mu.Lock()
	if s.lastExecution != nil && s.lastExecution.ExecutionID == id {
		s.lastExecution = result
	}
	s.mu.Unlock()
	return nil
}

func (s *Service) translateChildOutputs(result *model.ExecutionResult) error {
	if result == nil || result.Workflow == nil || result.TriggerID == "" {
		return nil
	}
	ctx := model.NewExecutionContext(result.Workflow)
	ctx.RunOutputs = result.RunOutputs
	for i, item := range result.OutputData {
		inputs, err := ctx.LinkedItems(item, result.TriggerID)
		if err != nil {
			return err
		}
		result.OutputData[i].PairedItem = model.PairAll(inputs)
	}
	return nil
}
