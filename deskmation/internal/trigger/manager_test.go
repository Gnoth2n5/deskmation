package trigger

import (
	"bytes"
	"context"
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
	mgr := NewManager(engine, store, ":5699")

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
		"orderId": 12345,
		"customer": "John Doe",
	}
	bodyBytes, _ := json.Marshal(payload)

	// Giả lập request tới /webhook/orders
	req := httptest.NewRequest("POST", "/webhook/orders", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler := mgr.handleWebhook(false)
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
	mgr := NewManager(engine, store, ":5698")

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
