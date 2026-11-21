package slack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deskmation/internal/model"
)

func TestSlackNode_Descriptor(t *testing.T) {
	node := &SlackNode{}
	desc := node.Descriptor()
	if desc.Type != "deskmation.slack" {
		t.Fatalf("Expected type deskmation.slack, got %s", desc.Type)
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0] != "main" {
		t.Fatalf("Expected main output, got %v", desc.Outputs)
	}
}

func TestSlackNode_Execute_Success(t *testing.T) {
	var receivedBody map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&receivedBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &SlackNode{}

	node := &model.Node{
		ID:   "slack-1",
		Type: "deskmation.slack",
		Parameters: map[string]interface{}{
			"webhookUrl": server.URL,
			"text":       "Task {{ $json.task }} finished!",
			"channel":    "#general",
			"username":   "Notifier",
			"iconEmoji":  ":tada:",
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"task": "Backup"}},
	}

	res, err := nodeRunner.Execute(ctx, execCtx, node, inputItems)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if receivedBody["text"] != "Task Backup finished!" {
		t.Errorf("Unexpected text: %v", receivedBody["text"])
	}
	if receivedBody["channel"] != "#general" {
		t.Errorf("Unexpected channel: %v", receivedBody["channel"])
	}
	if receivedBody["username"] != "Notifier" {
		t.Errorf("Unexpected username: %v", receivedBody["username"])
	}
	if receivedBody["icon_emoji"] != ":tada:" {
		t.Errorf("Unexpected icon_emoji: %v", receivedBody["icon_emoji"])
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 result item, got %v", res)
	}
	if res[0][0].JSON["success"] != true || res[0][0].JSON["response"] != "ok" {
		t.Errorf("Expected success = true, response = ok, got %v", res[0][0].JSON)
	}
}

func TestSlackNode_Execute_WithCredential(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("slack-cred", map[string]interface{}{
		"webhookUrl": server.URL,
	})

	node := &model.Node{
		ID: "slack-cred-node",
		Credentials: map[string]string{
			"slackWebhook": "slack-cred",
		},
		Parameters: map[string]interface{}{
			"text": "Daily summary",
		},
	}

	nodeRunner := &SlackNode{}
	_, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err != nil {
		t.Fatalf("Unexpected error with credential: %v", err)
	}
	if !called {
		t.Errorf("Server was not called")
	}
}

func TestSlackNode_Execute_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("channel_not_found"))
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &SlackNode{}

	node := &model.Node{
		ID: "slack-err",
		Parameters: map[string]interface{}{
			"webhookUrl": server.URL,
			"text":       "Test",
		},
	}

	_, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err == nil {
		t.Fatalf("Expected error, got nil")
	}
	if !strings.Contains(err.Error(), "channel_not_found") {
		t.Errorf("Expected 'channel_not_found' in error, got: %v", err)
	}
}

func TestSlackNode_Validations(t *testing.T) {
	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &SlackNode{}

	// 1. Missing webhookUrl
	n1 := &model.Node{ID: "n1", Parameters: map[string]interface{}{"text": "hi"}}
	_, err := nodeRunner.Execute(ctx, execCtx, n1, nil)
	if err == nil || !strings.Contains(err.Error(), "webhookUrl is required") {
		t.Errorf("Expected webhookUrl required error, got %v", err)
	}

	// 2. Empty text
	n2 := &model.Node{ID: "n2", Parameters: map[string]interface{}{"webhookUrl": "http://example.com", "text": "   "}}
	_, err = nodeRunner.Execute(ctx, execCtx, n2, nil)
	if err == nil || !strings.Contains(err.Error(), "Add message text or blocks") {
		t.Errorf("Expected Add message text or blocks error, got %v", err)
	}
}
