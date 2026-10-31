package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestStorageCRUD(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "deskmation_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	store, err := NewStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to init storage: %v", err)
	}
	defer store.Close()

	wf := &model.Workflow{
		ID:        "wf_test_1",
		Name:      "Test Persistence",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Nodes: []model.Node{
			{
				ID:   "node_1",
				Name: "Start",
				Type: "deskmation.manualTrigger",
			},
		},
	}

	// 1. Save
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatalf("Failed to save workflow: %v", err)
	}

	// 2. Get
	retrieved, err := store.GetWorkflow("wf_test_1")
	if err != nil {
		t.Fatalf("Failed to get workflow: %v", err)
	}
	if retrieved.Name != "Test Persistence" {
		t.Errorf("Expected name 'Test Persistence', got '%s'", retrieved.Name)
	}

	// 3. List
	all, err := store.ListWorkflows()
	if err != nil {
		t.Fatalf("Failed to list workflows: %v", err)
	}
	if len(all) != 1 {
		t.Errorf("Expected 1 workflow, got %d", len(all))
	}

	// 4. Save Execution
	exec := &model.ExecutionResult{
		ExecutionID: "exec_1",
		WorkflowID:  "wf_test_1",
		Status:      "success",
		StartedAt:   time.Now(),
		FinishedAt:  time.Now(),
	}
	if err := store.SaveExecution(exec); err != nil {
		t.Fatalf("Failed to save execution: %v", err)
	}
}
