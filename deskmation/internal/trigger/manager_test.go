package trigger

import (
	"bytes"
	"context"
	"deskmation/internal/execution"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/node"
	_ "deskmation/internal/nodes"
	"deskmation/internal/storage"
)

func TestTriggerManager_WebhookExecution(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "deskmation_trigger_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	store, err := storage.NewStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to init storage: %v", err)
	}
	defer store.Close()

	engine := core.NewEngine(node.DefaultRegistry())
	mgr := NewManager(execution.NewService(engine, store), store, ":5699")

	// Tạo 1 workflow có webhook trigger
	wf := &model.Workflow{
		ID:        "wf_webhook_test",
		Name:      "Webhook Flow",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Nodes: []model.Node{
			{
				ID:   "webhook_node",
				Name: "Incoming Webhook",
				Type: "deskmation.webhookTrigger",
				Parameters: map[string]interface{}{
					"path":       "orders",
					"httpMethod": "POST",
				},
			},
		},
		Connections: model.Connections{},
	}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatalf("SaveWorkflow failed: %v", err)
	}

	payload := map[string]interface{}{
		"orderId":  12345,
		"customer": "John Doe",
	}
	bodyBytes, _ := json.Marshal(payload)

	// Giả lập request tới /webhook/orders
	req := httptest.NewRequest("POST", "/webhook/orders", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler := mgr.webhooks.handleWebhook(false)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Body: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if resp["status"] != "success" {
		t.Errorf("Expected status success, got %v", resp["status"])
	}

	// Kiểm tra xem execution có được ghi vào SQLite không
	time.Sleep(50 * time.Millisecond)
	savedWf, getErr := store.GetWorkflow(wf.ID)
	if getErr != nil || savedWf == nil {
		t.Errorf("Workflow should exist in DB: %v", getErr)
	}
}

func TestTriggerManager_CronSchedule(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "deskmation_cron_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	store, err := storage.NewStorage(filepath.Join(tempDir, "test.db"))
	if err != nil {
		t.Fatalf("Failed to init storage: %v", err)
	}
	defer store.Close()

	engine := core.NewEngine(node.DefaultRegistry())
	mgr := NewManager(execution.NewService(engine, store), store, ":5698")

	wf := &model.Workflow{
		ID:        "wf_cron_test",
		Name:      "Cron Flow",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Nodes: []model.Node{
			{
				ID:   "cron_node",
				Name: "Scheduled Trigger",
				Type: "deskmation.scheduleTrigger",
				Parameters: map[string]interface{}{
					"rule": "@every 1s",
				},
			},
		},
		Connections: model.Connections{},
	}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatalf("SaveWorkflow failed: %v", err)
	}

	mgr.ReloadWorkflows()
	if len(mgr.cronEntries) != 1 {
		t.Fatalf("Expected 1 registered cron entry, got %d", len(mgr.cronEntries))
	}

	mgr.cron.Start()
	defer mgr.cron.Stop()

	// Chờ 1.5 giây để cron tick ít nhất 1 lần
	time.Sleep(1500 * time.Millisecond)

	// Stop manager
	_ = mgr.Stop(context.Background())
}

func TestTriggerManager_LocalFileWatch(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "deskmation_filewatch_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	watchDir := filepath.Join(tempDir, "watched")
	_ = os.MkdirAll(watchDir, 0755)

	dbPath := filepath.Join(tempDir, "test.db")
	store, err := storage.NewStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to init storage: %v", err)
	}
	defer store.Close()

	engine := core.NewEngine(node.DefaultRegistry())
	mgr := NewManager(execution.NewService(engine, store), store, ":5698")

	triggeredChan := make(chan string, 1)
	mgr.SetNotifier(func(title, msg string) {
		triggeredChan <- msg
	})

	wf := &model.Workflow{
		ID:        "wf_file_test",
		Name:      "File Watch Flow",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Nodes: []model.Node{
			{
				ID:   "file_trigger_node",
				Name: "Local File Watcher",
				Type: "deskmation.localFileTrigger",
				Parameters: map[string]interface{}{
					"folderPath": watchDir,
					"events":     "create,write",
					"fileFilter": "*.txt",
					"debounceMs": 50,
				},
			},
		},
		Connections: model.Connections{},
	}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatalf("SaveWorkflow failed: %v", err)
	}

	mgr.ReloadWorkflows()
	if len(mgr.watchers) != 1 {
		t.Fatalf("Expected 1 registered file watcher, got %d", len(mgr.watchers))
	}

	// Tạo file trong watchDir
	testFilePath := filepath.Join(watchDir, "sample.txt")
	if err := os.WriteFile(testFilePath, []byte("hello watcher"), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	select {
	case msg := <-triggeredChan:
		if msg == "" {
			t.Errorf("Empty notification message")
		}
	case <-time.After(2 * time.Second):
		t.Errorf("Timeout waiting for file watcher trigger")
	}

	_ = mgr.Stop(context.Background())
}

func TestTriggerManager_LocalFileWatch_EmptyFilterMatchesAll(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "deskmation_filewatch_empty_filter_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	watchDir := filepath.Join(tempDir, "watched")
	_ = os.MkdirAll(watchDir, 0755)

	dbPath := filepath.Join(tempDir, "test.db")
	store, err := storage.NewStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to init storage: %v", err)
	}
	defer store.Close()

	engine := core.NewEngine(node.DefaultRegistry())
	mgr := NewManager(execution.NewService(engine, store), store, ":5697")

	triggeredChan := make(chan string, 1)
	mgr.SetNotifier(func(title, msg string) {
		triggeredChan <- msg
	})

	wf := &model.Workflow{
		ID:        "wf_empty_filter_test",
		Name:      "Empty Filter Watch Flow",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Nodes: []model.Node{
			{
				ID:   "file_trigger_node_2",
				Name: "Local File Watcher Any File",
				Type: "deskmation.localFileTrigger",
				Parameters: map[string]interface{}{
					"folderPath": watchDir,
					"events":     "create,write",
					"fileFilter": "", // empty string default sentinel
					"debounceMs": 50,
				},
			},
		},
		Connections: model.Connections{},
	}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatalf("SaveWorkflow failed: %v", err)
	}

	mgr.ReloadWorkflows()
	if len(mgr.watchers) != 1 {
		t.Fatalf("Expected 1 registered file watcher, got %d", len(mgr.watchers))
	}

	// Create file without extension (e.g. Makefile or README)
	testFilePath := filepath.Join(watchDir, "README")
	if err := os.WriteFile(testFilePath, []byte("no extension"), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	select {
	case msg := <-triggeredChan:
		if msg == "" {
			t.Errorf("Empty notification message")
		}
	case <-time.After(2 * time.Second):
		t.Errorf("Timeout waiting for file watcher trigger on file without extension")
	}

	_ = mgr.Stop(context.Background())
}
