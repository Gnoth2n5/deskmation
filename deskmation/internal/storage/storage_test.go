package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/vault"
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

	// 5. Test Credentials with Vault
	vaultKeyPath := filepath.Join(tempDir, ".vault.key")
	v, err := vault.NewVaultWithKeyFile(vaultKeyPath)
	if err != nil {
		t.Fatalf("Failed to create vault: %v", err)
	}
	store.SetVault(v)

	cred := &model.Credential{
		ID:   "cred_test_1",
		Name: "GitHub Token",
		Type: "httpBearerAuth",
		Data: map[string]interface{}{
			"token": "ghp_secretToken12345",
		},
	}

	if err := store.SaveCredential(cred); err != nil {
		t.Fatalf("Failed to save credential: %v", err)
	}

	// Verify encryption in DB (DataEncrypted must not be plaintext)
	if cred.DataEncrypted == "" || cred.DataEncrypted == "ghp_secretToken12345" {
		t.Fatalf("Expected encrypted payload, got: %s", cred.DataEncrypted)
	}

	// Retrieve and verify decryption
	fetchedCred, err := store.GetCredential("cred_test_1")
	if err != nil {
		t.Fatalf("Failed to get credential: %v", err)
	}
	if fetchedCred.Data["token"] != "ghp_secretToken12345" {
		t.Fatalf("Expected decrypted token 'ghp_secretToken12345', got %v", fetchedCred.Data["token"])
	}

	// List summaries
	credList, err := store.ListCredentials()
	if err != nil {
		t.Fatalf("Failed to list credentials: %v", err)
	}
	if len(credList) != 1 || credList[0].Name != "GitHub Token" {
		t.Fatalf("Unexpected credential list: %+v", credList)
	}

	// Delete
	if err := store.DeleteCredential("cred_test_1"); err != nil {
		t.Fatalf("Failed to delete credential: %v", err)
	}
	_, err = store.GetCredential("cred_test_1")
	if err == nil {
		t.Fatal("Expected error getting deleted credential, but got nil")
	}

	// 6. Test Executions Query & Details
	execList, err := store.ListExecutions(10)
	if err != nil {
		t.Fatalf("Failed to list executions: %v", err)
	}
	if len(execList) != 1 {
		t.Fatalf("Expected 1 execution summary, got %d", len(execList))
	}
	if execList[0].WorkflowName != "Test Persistence" {
		t.Errorf("Expected workflow name 'Test Persistence', got '%s'", execList[0].WorkflowName)
	}

	execDetail, err := store.GetExecution("exec_1")
	if err != nil {
		t.Fatalf("Failed to get execution detail: %v", err)
	}
	if execDetail.Status != "success" {
		t.Errorf("Expected status 'success', got '%s'", execDetail.Status)
	}

	if err := store.ClearExecutions(); err != nil {
		t.Fatalf("Failed to clear executions: %v", err)
	}
	clearedList, err := store.ListExecutions(10)
	if err != nil || len(clearedList) != 0 {
		t.Fatalf("Expected 0 executions after clear, got %d (err: %v)", len(clearedList), err)
	}

	// 7. Test DeleteWorkflow
	if err := store.DeleteWorkflow("wf_test_1"); err != nil {
		t.Fatalf("Failed to delete workflow: %v", err)
	}
	_, err = store.GetWorkflow("wf_test_1")
	if err == nil {
		t.Fatal("Expected error getting deleted workflow, got nil")
	}
}
