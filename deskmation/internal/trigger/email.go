package trigger

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes/emailtrigger"
	"errors"
	"fmt"
	"io"
	"time"
)

func (m *Manager) runEmailWatcher(ctx context.Context, wf *model.Workflow, current model.Node, onEvent func([]model.Item)) {
	interval := node.ToInt(current.Parameters["pollInterval"], 60)
	if interval < 5 || interval > 3600 {
		m.notify("Email", wf.Name, fmt.Errorf("Email poll interval must be from 5 to 3,600 seconds"), nil, "")
		return
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()
	for {
		received, err := m.pollEmail(ctx, wf, current, onEvent)
		if err != nil && ctx.Err() == nil {
			m.notify("Email", wf.Name, err, nil, "")
		}
		if onEvent != nil && received && err == nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *Manager) pollEmail(ctx context.Context, wf *model.Workflow, current model.Node, onEvent func([]model.Item)) (bool, error) {
	if m.storage == nil {
		return false, fmt.Errorf("The email credential service is unavailable")
	}
	id := current.Credentials["imap"]
	if id == "" {
		return false, fmt.Errorf("Select an IMAP credential")
	}
	credential, err := m.storage.GetCredential(id)
	if err != nil {
		return false, err
	}
	if credential.Type != "imap" {
		return false, fmt.Errorf("Select an IMAP credential")
	}
	cursor := model.IMAPCursor{}
	if onEvent == nil {
		cursor, err = m.storage.GetIMAPCursor(wf.ID, current.ID)
		if err != nil {
			return false, err
		}
	}
	received := false
	_, err = emailtrigger.Poll(ctx, current, credential.Data, cursor, func(next model.IMAPCursor, item model.Item) error {
		if onEvent != nil {
			if !received {
				onEvent([]model.Item{item})
				received = true
			}
			return io.EOF
		}
		if cursor.Identity != next.Identity || cursor.UIDValidity != next.UIDValidity {
			cursor = model.IMAPCursor{Identity: next.Identity, UIDValidity: next.UIDValidity}
			if err := m.storage.SaveIMAPCursor(wf.ID, current.ID, cursor); err != nil {
				return err
			}
		}
		pending, pendingErr := m.storage.HasPendingIMAPExecution(wf.ID, current.ID, next)
		if pendingErr != nil {
			return pendingErr
		}
		if pending {
			return io.EOF
		}
		result, runErr := m.execution.RunTriggered(ctx, wf, current.ID, []model.Item{item}, next)
		m.notify("Email", wf.Name, runErr, result, "Email processed")
		if runErr != nil {
			return runErr
		}
		if result != nil && result.Status == "waiting" {
			received = true
			return io.EOF
		}
		if result == nil || result.Status != "success" {
			if result != nil {
				return fmt.Errorf("The email workflow did not finish successfully: %s", result.Error)
			}
			return fmt.Errorf("The email workflow returned no result")
		}
		err := m.storage.SaveIMAPCursor(wf.ID, current.ID, next)
		if err == nil {
			received = true
		}
		return err
	})
	if errors.Is(err, io.EOF) {
		return received, nil
	}
	return received, err
}

func (m *Manager) CompleteExecution(result *model.ExecutionResult) error {
	if m.storage == nil || result.TriggerCursor == nil || result.ParentExecutionID != "" {
		return nil
	}
	current, err := m.storage.GetIMAPCursor(result.WorkflowID, result.TriggerID)
	if err != nil {
		return err
	}
	next := *result.TriggerCursor
	if current.Identity != next.Identity || current.UIDValidity != next.UIDValidity || current.UID >= next.UID {
		return nil
	}
	return m.storage.SaveIMAPCursor(result.WorkflowID, result.TriggerID, next)
}
