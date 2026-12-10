package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
	"strings"
	"sync"
)

type Store interface {
	GetWorkflow(string) (*model.Workflow, error)
	SaveExecution(*model.ExecutionResult) error
}

type Service struct {
	onCompleted      func(*model.ExecutionResult) error
	engine           *core.Engine
	storage          Store
	mu               sync.Mutex
	activeCancel     context.CancelFunc
	lastExecution    *model.ExecutionResult
	inputSignatures  map[string]string
	outputSignatures map[string]string
	onNode           func(string, model.NodeExecutionResult)
	resumeBaseURL    string
	stopCancel       context.CancelFunc
	background       context.Context
	resuming         map[string]context.CancelFunc
	closing          bool
	wg               sync.WaitGroup
	wake             chan struct{}
}

func NewService(engine *core.Engine, store Store) *Service {
	service := &Service{engine: engine, storage: store, resuming: map[string]context.CancelFunc{}, wake: make(chan struct{}, 1)}
	if engine != nil {
		engine.SetWorkflowRunner(service)
		if credentials, ok := store.(core.CredentialResolver); ok {
			engine.SetCredentialResolver(credentials)
		}
	}
	return service
}

func (s *Service) SetNodeNotifier(notify func(string, model.NodeExecutionResult)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onNode = notify
}

func (s *Service) WebhookBaseURL() string { s.mu.Lock(); defer s.mu.Unlock(); return s.resumeBaseURL }

func (s *Service) ValidateWorkflow(wf *model.Workflow) error {
	_, _, err := s.engine.ExecutionSignatures(wf)
	return err
}

func (s *Service) SetCompletionNotifier(notify func(*model.ExecutionResult) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onCompleted = notify
}

func (s *Service) Record(result *model.ExecutionResult) {
	if result == nil || s.storage == nil {
		return
	}
	if err := s.storage.SaveExecution(result); err != nil {
		result.Error = strings.TrimSpace(result.Error + " Execution history could not be saved: " + err.Error())
		if result.Status == "waiting" {
			result.Status = "error"
			result.Checkpoint = nil
			for id, record := range result.NodeResults {
				if record.Status == "waiting" {
					record.Status = "error"
					record.Error = result.Error
					result.NodeResults[id] = record
				}
			}
		}
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) RunTriggered(ctx context.Context, wf *model.Workflow, triggerID string, items []model.Item, receipt ...model.IMAPCursor) (*model.ExecutionResult, error) {
	options := core.RunOptions{TriggerID: triggerID, TriggerData: items}
	if len(receipt) > 0 {
		options.TriggerCursor = &receipt[0]
	}
	result, err := s.runEngine(ctx, wf, options)
	s.Record(result)
	if result != nil && result.Status == "error" && ctx.Err() == nil {
		errorResult, errorErr := s.RunErrorWorkflow(ctx, wf, result)
		s.Record(errorResult)
		if errorErr != nil {
			result.Error += " Error workflow could not run: " + errorErr.Error()
		}
		if errorResult != nil && errorResult.Status == "error" {
			result.Error += " Error workflow failed: " + errorResult.Error
		}
	}
	return result, err
}
