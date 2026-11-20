package trigger

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/execution"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWebhookListenerCapturesOneEventAndCloses(t *testing.T) {
	manager := NewManager(execution.NewService(core.NewEngine(node.DefaultRegistry()), nil), nil, "127.0.0.1:0")
	defer manager.Stop(context.Background())
	wf := &model.Workflow{Nodes: []model.Node{{ID: "trigger", Type: "deskmation.webhookTrigger", Parameters: map[string]interface{}{"path": "test-event", "httpMethod": "POST"}}}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan []model.Item, 1)
	go func() { data, _ := manager.Listen(ctx, wf, "trigger"); done <- data }()
	for {
		manager.webhooks.mu.Lock()
		ready := len(manager.webhooks.listeners) == 1
		manager.webhooks.mu.Unlock()
		if ready {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("listener did not start")
		}
		time.Sleep(time.Millisecond)
	}
	response := httptest.NewRecorder()
	manager.webhooks.handleWebhook(true).ServeHTTP(response, httptest.NewRequest("POST", "/webhook-test/test-event", strings.NewReader(`{"value":"real event"}`)))
	if response.Code != 202 {
		t.Fatalf("test request failed: %d", response.Code)
	}
	data := <-done
	if len(data) != 1 || data[0].JSON["body"] == nil {
		t.Fatalf("event input was not captured: %+v", data)
	}
	after := httptest.NewRecorder()
	manager.webhooks.handleWebhook(true).ServeHTTP(after, httptest.NewRequest("POST", "/webhook-test/test-event", nil))
	if after.Code != 404 {
		t.Fatal("test route must close after the event")
	}
}

func TestEveryFiveMinutePreset(t *testing.T) {
	if ruleToCron("every5Minutes") != "*/5 * * * *" {
		t.Fatal("preset does not map to a cron rule")
	}
}
