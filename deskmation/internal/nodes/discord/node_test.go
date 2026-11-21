package discord

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deskmation/internal/model"
)

func TestDiscordNode_Descriptor(t *testing.T) {
	node := &DiscordNode{}
	desc := node.Descriptor()
	if desc.Type != "deskmation.discord" {
		t.Fatalf("Expected type deskmation.discord, got %s", desc.Type)
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0] != "main" {
		t.Fatalf("Expected main output, got %v", desc.Outputs)
	}
}

func TestDiscordNode_Execute_Success(t *testing.T) {
	var receivedBody map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&receivedBody)
		w.WriteHeader(http.StatusNoContent) // Discord returns 204
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &DiscordNode{}

	node := &model.Node{
		ID:   "dc-1",
		Type: "deskmation.discord",
		Parameters: map[string]interface{}{
			"webhookUrl": server.URL,
			"content":    "Deployment {{ $json.env }} completed!",
			"username":   "CI-Bot",
			"avatarUrl":  "https://example.com/bot.png",
			"tts":        true,
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"env": "Production"}},
	}

	res, err := nodeRunner.Execute(ctx, execCtx, node, inputItems)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if receivedBody["content"] != "Deployment Production completed!" {
		t.Errorf("Unexpected content: %v", receivedBody["content"])
	}
	if receivedBody["username"] != "CI-Bot" {
		t.Errorf("Unexpected username: %v", receivedBody["username"])
	}
	if receivedBody["avatar_url"] != "https://example.com/bot.png" {
		t.Errorf("Unexpected avatar_url: %v", receivedBody["avatar_url"])
	}
	if receivedBody["tts"] != true {
		t.Errorf("Unexpected tts: %v", receivedBody["tts"])
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 result item, got %v", res)
	}
	if res[0][0].JSON["success"] != true || res[0][0].JSON["statusCode"] != 204 {
		t.Errorf("Expected success = true, statusCode = 204, got %v", res[0][0].JSON)
	}
}

func TestDiscordNode_Execute_WithCredential(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("dc-cred", map[string]interface{}{
		"webhookUrl": server.URL,
	})

	node := &model.Node{
		ID: "dc-cred-node",
		Credentials: map[string]string{
			"discordWebhook": "dc-cred",
		},
		Parameters: map[string]interface{}{
			"content": "Alert!",
		},
	}

	nodeRunner := &DiscordNode{}
	_, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err != nil {
		t.Fatalf("Unexpected error with credential: %v", err)
	}
	if !called {
		t.Errorf("Server was not called")
	}
}

func TestDiscordNode_Execute_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message": "Invalid Webhook Token"}`))
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &DiscordNode{}

	node := &model.Node{
		ID: "dc-err",
		Parameters: map[string]interface{}{
			"webhookUrl": server.URL,
			"content":    "Test",
		},
	}

	_, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err == nil {
		t.Fatalf("Expected error, got nil")
	}
	if !strings.Contains(err.Error(), "Invalid Webhook Token") {
		t.Errorf("Expected 'Invalid Webhook Token' in error, got: %v", err)
	}
}

func TestDiscordNode_Validations(t *testing.T) {
	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &DiscordNode{}

	// 1. Missing webhookUrl
	n1 := &model.Node{ID: "n1", Parameters: map[string]interface{}{"content": "hi"}}
	_, err := nodeRunner.Execute(ctx, execCtx, n1, nil)
	if err == nil || !strings.Contains(err.Error(), "webhookUrl is required") {
		t.Errorf("Expected webhookUrl required error, got %v", err)
	}

	// 2. Empty content
	n2 := &model.Node{ID: "n2", Parameters: map[string]interface{}{"webhookUrl": "http://example.com", "content": "  "}}
	_, err = nodeRunner.Execute(ctx, execCtx, n2, nil)
	if err == nil || !strings.Contains(err.Error(), "Add message text, embeds, or a file") {
		t.Errorf("Expected Add message text, embeds, or a file error, got %v", err)
	}
}
