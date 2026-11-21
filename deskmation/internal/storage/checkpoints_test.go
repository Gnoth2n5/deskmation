package storage

import (
	"deskmation/internal/model"
	"path/filepath"
	"testing"
)

func TestClearKeepsChildDataForWaitingParent(t *testing.T) {
	s, err := NewStorage(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, result := range []*model.ExecutionResult{
		{ExecutionID: "child", Status: "success"},
		{ExecutionID: "old", Status: "success"},
		{ExecutionID: "parent", Status: "waiting", Checkpoint: &model.ExecutionCheckpoint{Wait: &model.WaitCheckpoint{Mode: "child", ChildExecutionID: "child"}}},
	} {
		if err := s.SaveExecution(result); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ClearExecutions(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"child", "parent"} {
		if _, err := s.GetExecution(id); err != nil {
			t.Fatalf("Clear removed %s", id)
		}
	}
	if _, err := s.GetExecution("old"); err == nil {
		t.Fatal("Completed history was not cleared")
	}
}

func TestInterruptedExecutionKeepsItsSnapshot(t *testing.T) {
	s, err := NewStorage(filepath.Join(t.TempDir(), "interrupted.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.SaveExecution(&model.ExecutionResult{ExecutionID: "run", Status: "running", Workflow: &model.Workflow{ID: "wf", Name: "Original"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecoverInterruptedExecutions(); err != nil {
		t.Fatal(err)
	}
	result, err := s.GetExecution("run")
	if err != nil || result.Status != "error" || result.Workflow == nil || result.Workflow.Name != "Original" {
		t.Fatal("Recovery lost the interrupted snapshot")
	}
}
