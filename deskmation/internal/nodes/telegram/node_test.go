package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deskmation/internal/model"
)

func TestTelegramNode_Descriptor(t *testing.T) {
	node := &TelegramNode{}
	desc := node.Descriptor()
	if desc.Type != "deskmation.telegram" {
		t.Fatalf("Expected type deskmation.telegram, got %s", desc.Type)
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0] != "main" {
		t.Fatalf("Expected main output, got %v", desc.Outputs)
	}
}

func TestTelegramNode_Execute_Success(t *testing.T) {
	var receivedURL string
	var receivedBody map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedURL = r.URL.String()
		_ = json.NewDecoder(r.Body).Decode(&receivedBody)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok": true,
			"result": map[string]interface{}{
				"message_id": 42,
				"text":       "Hello from Deskmation!",
			},
		})
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &TelegramNode{}

	node := &model.Node{
		ID:   "tg-1",
		Type: "deskmation.telegram",
		Parameters: map[string]interface{}{
			"apiEndpoint": server.URL,
			"botToken":    "test_token_123",
			"chatId":      "987654321",
			"text":        "Hello from {{ $json.sender }}!",
			"parseMode":   "HTML",
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"sender": "Deskmation"}},
	}

	res, err := nodeRunner.Execute(ctx, execCtx, node, inputItems)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !strings.Contains(receivedURL, "/bottest_token_123/sendMessage") {
		t.Errorf("Unexpected request URL: %s", receivedURL)
	}
	if receivedBody["chat_id"] != "987654321" {
		t.Errorf("Unexpected chat_id: %v", receivedBody["chat_id"])
	}
	if receivedBody["text"] != "Hello from Deskmation!" {
		t.Errorf("Unexpected text: %v", receivedBody["text"])
	}
	if receivedBody["parse_mode"] != "HTML" {
		t.Errorf("Unexpected parse_mode: %v", receivedBody["parse_mode"])
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 result item, got %v", res)
	}
	if res[0][0].JSON["ok"] != true {
		t.Errorf("Expected ok = true in response")
	}
}

func TestTelegramNode_Execute_WithCredential(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.String(), "/botmy_cred_token/sendMessage") {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "description": "Unauthorized"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "result": map[string]interface{}{"message_id": 99}})
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("tg-cred", map[string]interface{}{
		"botToken": "my_cred_token",
	})

	node := &model.Node{
		ID:   "tg-cred-test",
		Type: "deskmation.telegram",
		Credentials: map[string]string{
			"telegramApi": "tg-cred",
		},
		Parameters: map[string]interface{}{
			"apiEndpoint": server.URL,
			"chatId":      "123",
			"text":        "Ping",
		},
	}

	nodeRunner := &TelegramNode{}
	res, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err != nil {
		t.Fatalf("Unexpected error with credential: %v", err)
	}
	if res[0][0].JSON["ok"] != true {
		t.Errorf("Expected ok response")
	}
}

func TestTelegramNode_Execute_ErrorFromAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":          false,
			"description": "Bad Request: chat not found",
		})
	}))
	defer server.Close()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &TelegramNode{}

	node := &model.Node{
		ID:   "tg-err",
		Type: "deskmation.telegram",
		Parameters: map[string]interface{}{
			"apiEndpoint": server.URL,
			"botToken":    "valid_token",
			"chatId":      "invalid_chat",
			"text":        "Test",
		},
	}

	_, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err == nil {
		t.Fatalf("Expected error from telegram API, got nil")
	}
	if !strings.Contains(err.Error(), "chat not found") {
		t.Errorf("Expected 'chat not found' in error, got: %v", err)
	}
}

func TestTelegramNode_MissingParameters(t *testing.T) {
	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &TelegramNode{}

	// 1. Missing botToken
	node1 := &model.Node{
		ID:         "tg-no-token",
		Parameters: map[string]interface{}{"chatId": "123", "text": "hello"},
	}
	_, err := nodeRunner.Execute(ctx, execCtx, node1, nil)
	if err == nil || !strings.Contains(err.Error(), "botToken is required") {
		t.Errorf("Expected missing botToken error, got %v", err)
	}

	// 2. Missing chatId
	node2 := &model.Node{
		ID:         "tg-no-chat",
		Parameters: map[string]interface{}{"botToken": "abc", "text": "hello"},
	}
	_, err = nodeRunner.Execute(ctx, execCtx, node2, nil)
	if err == nil || !strings.Contains(err.Error(), "chatId is required") {
		t.Errorf("Expected missing chatId error, got %v", err)
	}
}

