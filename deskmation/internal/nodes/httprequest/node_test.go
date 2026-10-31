package httprequest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"deskmation/internal/model"
)

func TestHTTPRequest_GetSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message": "hello world"}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_1",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":    ts.URL,
			"method": "GET",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 output item, got %+v", res)
	}

	statusCode := res[0][0].JSON["statusCode"]
	if statusCode != 200 {
		t.Errorf("Expected status 200, got %v", statusCode)
	}
}

func TestHTTPRequest_WithBearerCredential(t *testing.T) {
	var capturedAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "authed"}`))
	}))
	defer ts.Close()

	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("my_token_id", map[string]interface{}{
		"token": "secret_jwt_token",
	})

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_auth",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":    ts.URL,
			"method": "GET",
		},
		Credentials: map[string]string{
			"httpBearerAuth": "my_token_id",
		},
	}

	_, err := n.Execute(context.Background(), execCtx, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if capturedAuth != "Bearer secret_jwt_token" {
		t.Errorf("Expected 'Bearer secret_jwt_token', got '%s'", capturedAuth)
	}
}

func TestHTTPRequest_RetryPolicy(t *testing.T) {
	var attempts int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attempts, 1)
		if count < 3 {
			w.WriteHeader(http.StatusBadGateway) // 502
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success": true}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_retry",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":          ts.URL,
			"method":       "GET",
			"retryOnFail":  true,
			"maxRetries":   3,
			"retryDelayMs": 10,
		},
	}

	execCtx := model.NewExecutionContext(&model.Workflow{})
	res, err := n.Execute(context.Background(), execCtx, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if atomic.LoadInt32(&attempts) != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}

	if res[0][0].JSON["statusCode"] != 200 {
		t.Errorf("Expected final status 200, got %v", res[0][0].JSON["statusCode"])
	}
}
