package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
)

func (s *Service) RunWebhook(ctx context.Context, wf *model.Workflow, triggerID string, items []model.Item, respond func(model.WebhookReply) error) (*model.ExecutionResult, error) {
	result, err := s.runEngine(ctx, wf, core.RunOptions{TriggerID: triggerID, TriggerData: items, Respond: respond})
	s.Record(result)
	if result != nil && result.Status == "error" && ctx.Err() == nil {
		errorResult, _ := s.RunErrorWorkflow(ctx, wf, result)
		s.Record(errorResult)
	}
	return result, err
}
