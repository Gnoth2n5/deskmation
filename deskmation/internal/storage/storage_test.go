package storage

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

func BenchmarkExecutionHistory(b *testing.B) {
	store, err := NewStorage(filepath.Join(b.TempDir(), "test.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	tx, err := store.db.Begin()
	if err != nil {
		b.Fatal(err)
	}
	defer tx.Rollback()
	statement, err := tx.Prepare("INSERT INTO executions (id, workflow_id, status, data_json, started_at, finished_at) VALUES (?, 'test', 'success', '{}', ?, ?)")
	if err != nil {
		b.Fatal(err)
	}
	defer statement.Close()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 30000; i++ {
		stamp := start.Add(time.Duration(i) * time.Second)
		if _, err := statement.Exec(fmt.Sprint(i), stamp, stamp); err != nil {
			b.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := store.ListExecutions(100); err != nil {
			b.Fatal(err)
		}
	}
}

func TestHistoryIndexPreservesExistingRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	store, err := NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec("DROP INDEX IF EXISTS executions_started_at_idx"); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, i := range []int{2, 0, 1} {
		stamp := start.Add(time.Duration(i) * time.Hour)
		if err := store.SaveExecution(&model.ExecutionResult{ExecutionID: fmt.Sprint(i), WorkflowID: "test", Status: "success", StartedAt: stamp, FinishedAt: stamp}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	list, err := store.ListExecutions(2)
	if err != nil || len(list) != 2 || list[0].ExecutionID != "2" || list[1].ExecutionID != "1" {
		t.Fatalf("Keep history ordering and limit: %+v, %v", list, err)
	}
	if _, err := store.GetExecution("0"); err != nil {
		t.Fatal("Older history must remain available:", err)
	}
	rows, err := store.db.Query("EXPLAIN QUERY PLAN SELECT id FROM executions ORDER BY started_at DESC LIMIT 100")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(detail, "TEMP B-TREE") {
			t.Fatal("History must use its time index:", detail)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentExecutionWrites(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	start := make(chan struct{})
	errors := make(chan error, 8)
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			errors <- store.SaveExecution(&model.ExecutionResult{
				ExecutionID: fmt.Sprintf("execution_%d", i), WorkflowID: "test", Status: "success",
				StartedAt: time.Now(), FinishedAt: time.Now(),
			})
		}()
	}
	close(start)
	workers.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Errorf("Execution history must be saved: %v", err)
		}
	}
	list, err := store.ListExecutions(8)
	if err != nil || len(list) != 8 {
		t.Fatalf("Expected eight execution records, got %d: %v", len(list), err)
	}
}

func TestCredentialReadReportsDecodeErrors(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	key, err := vault.NewVault(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store.SetVault(key)
	credential := &model.Credential{ID: "test", Name: "Test", Type: "httpBearerAuth", Data: map[string]interface{}{"token": "sample"}}
	if err := store.SaveCredential(credential); err != nil {
		t.Fatal(err)
	}
	wrongKey, err := vault.NewVault(bytes.Repeat([]byte{2}, 32))
	if err != nil {
		t.Fatal(err)
	}
	for name, current := range map[string]*vault.Vault{"different key": wrongKey, "missing vault": nil} {
		t.Run(name, func(t *testing.T) {
			store.SetVault(current)
			if _, err := store.GetCredential(credential.ID); err == nil {
				t.Fatal("A failed credential read must return an error")
			}
		})
	}
}

func TestCredentialWriteKeepsStoredDataOnFailure(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	key, err := vault.NewVault(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store.SetVault(key)
	credential := &model.Credential{ID: "test", Name: "Test", Type: "httpBearerAuth", Data: map[string]interface{}{"token": "sample"}}
	if err := store.SaveCredential(credential); err != nil {
		t.Fatal(err)
	}
	credential.Data = nil
	if err := store.SaveCredential(credential); err == nil {
		t.Fatal("Missing data must return an error")
	}
	credential.Data = map[string]interface{}{"token": "replacement"}
	store.SetVault(nil)
	if err := store.SaveCredential(credential); err == nil {
		t.Fatal("A missing vault must return an error")
	}
	store.SetVault(key)
	stored, err := store.GetCredential(credential.ID)
	if err != nil || stored.Data["token"] != "sample" {
		t.Fatalf("The stored credential must stay unchanged: %v", err)
	}
}

func TestWorkflowListReportsInvalidData(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SaveWorkflow(&model.Workflow{ID: "test", Name: "Test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec("UPDATE workflows SET data_json = ? WHERE id = ?", "invalid", "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ListWorkflows(); err == nil {
		t.Fatal("Invalid stored data must return an error")
	}
}
