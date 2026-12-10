package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
	"encoding/json"
)

type stateStore interface {
	LoadWorkflowState(string) (map[string]interface{}, int64, error)
	SaveWorkflowState(string, map[string]interface{}, int64) error
}

func (s *Service) runState(ctx context.Context, wf *model.Workflow, options core.RunOptions) (*model.ExecutionResult, error) {
	store, ok := s.storage.(stateStore)
	if !ok {
		return s.engine.Run(ctx, wf, options)
	}
	state, version, err := store.LoadWorkflowState(wf.ID)
	if err != nil {
		return nil, err
	}
	before, _ := json.Marshal(state)
	options.StaticData = state
	options.StaticVersion = version
	result, err := s.engine.Run(ctx, wf, options)
	if err == nil && result != nil && result.Status == "success" {
		after, _ := json.Marshal(result.StaticData)
		if string(before) != string(after) {
			if saveErr := store.SaveWorkflowState(wf.ID, result.StaticData, version); saveErr != nil {
				result.Status = "error"
				result.Error = saveErr.Error()
			}
		}
	}
	return result, err
}
