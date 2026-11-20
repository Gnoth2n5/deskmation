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
	engine           *core.Engine
	storage          Store
	mu               sync.Mutex
	activeCancel     context.CancelFunc
	lastExecution    *model.ExecutionResult
	inputSignatures  map[string]string
	outputSignatures map[string]string
	onNode           func(string, model.NodeExecutionResult)
}

func NewService(engine *core.Engine, store Store) *Service {
	service := &Service{engine: engine, storage: store}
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

func (s *Service) Record(result *model.ExecutionResult) {
	if result == nil || s.storage == nil {
		return
	}
	if err := s.storage.SaveExecution(result); err != nil {
		result.Error = strings.TrimSpace(result.Error + " Execution history could not be saved: " + err.Error())
	}
}

func (s *Service) RunTriggered(ctx context.Context, wf *model.Workflow, triggerID string, items []model.Item) (*model.ExecutionResult, error) {
	result, err := s.engine.Run(ctx, wf, core.RunOptions{TriggerID: triggerID, TriggerData: items})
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
