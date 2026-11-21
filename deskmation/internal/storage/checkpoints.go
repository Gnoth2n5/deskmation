package storage

import (
	"database/sql"
	"deskmation/internal/model"
	"encoding/json"
	"fmt"
	"time"
)

func (s *Storage) GetExecutionState(id string) (*model.ExecutionState, error) {
	var status string
	var waiting sql.NullString
	if err := s.db.QueryRow("SELECT status,json_extract(data_json,'$.checkpoint.wait') FROM executions WHERE id=?", id).Scan(&status, &waiting); err != nil {
		return nil, err
	}
	state := &model.ExecutionState{ExecutionID: id, Status: status}
	if waiting.Valid {
		if err := json.Unmarshal([]byte(waiting.String), &state.Wait); err != nil {
			return nil, err
		}
	}
	return state, nil
}

func (s *Storage) HasPendingIMAPExecution(workflowID, nodeID string, cursor model.IMAPCursor) (bool, error) {
	var exists bool
	err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM executions WHERE workflow_id=? AND status IN ('waiting','running') AND json_extract(data_json,'$.triggerId')=? AND json_extract(data_json,'$.triggerCursor.identity')=? AND json_extract(data_json,'$.triggerCursor.uidValidity')=?)`, workflowID, nodeID, cursor.Identity, cursor.UIDValidity).Scan(&exists)
	return exists, err
}

func (s *Storage) RecoverInterruptedExecutions() error {
	rows, err := s.db.Query("SELECT data_json FROM executions WHERE status='running'")
	if err != nil {
		return err
	}
	list := []*model.ExecutionResult{}
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			rows.Close()
			return err
		}
		var result model.ExecutionResult
		if err := json.Unmarshal([]byte(data), &result); err != nil {
			rows.Close()
			return err
		}
		list = append(list, &result)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, result := range list {
		result.Status = "error"
		result.Error = "The app stopped during execution. Retry this execution to run it again"
		result.FinishedAt = time.Now()
		result.Checkpoint = nil
		for id, record := range result.NodeResults {
			if record.Status == "running" || record.Status == "waiting" {
				record.Status = "error"
				record.Error = result.Error
				result.NodeResults[id] = record
			}
		}
		if err := s.SaveExecution(result); err != nil {
			return err
		}
	}
	return nil
}

func (s *Storage) ListWaitingExecutions() ([]*model.ExecutionResult, error) {
	rows, err := s.db.Query("SELECT data_json FROM executions WHERE status='waiting' ORDER BY started_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []*model.ExecutionResult{}
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var result model.ExecutionResult
		if err := json.Unmarshal([]byte(data), &result); err != nil {
			return nil, err
		}
		list = append(list, &result)
	}
	return list, rows.Err()
}

func (s *Storage) GetWaitingByToken(token string) (*model.ExecutionResult, error) {
	var data string
	if err := s.db.QueryRow("SELECT data_json FROM executions WHERE status='waiting' AND json_extract(data_json,'$.checkpoint.wait.token')=?", token).Scan(&data); err != nil {
		return nil, err
	}
	var result model.ExecutionResult
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Storage) ClaimWaitingExecution(id string) (*model.ExecutionResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var data string
	if err := tx.QueryRow("SELECT data_json FROM executions WHERE id=? AND status='waiting'", id).Scan(&data); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("This execution is already running or has ended")
		}
		return nil, err
	}
	var result model.ExecutionResult
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		return nil, err
	}
	if result.Checkpoint == nil || result.Checkpoint.Wait == nil {
		return nil, fmt.Errorf("The waiting checkpoint is missing")
	}
	running := result
	running.Status = "running"
	updated, err := json.Marshal(running)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec("UPDATE executions SET status='running',data_json=? WHERE id=? AND status='waiting'", string(updated), id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &result, nil
}
