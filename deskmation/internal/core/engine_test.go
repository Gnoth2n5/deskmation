package core

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

func TestEngineDAGWithIfCondition(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"ok":true}`)) }))
	defer server.Close()
	registry := nodes.DefaultRegistry()
	engine := NewEngine(registry)

	// Tạo workflow: ManualTrigger -> If Condition -> HTTP Request (ở nhánh True)
	wf := &model.Workflow{
		ID:        "test_wf_dag",
		Name:      "Test DAG with If",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Nodes: []model.Node{
			{
				ID:          "node_start",
				Name:        "Start",
				Type:        "deskmation.manualTrigger",
				TypeVersion: 1,
				Position:    model.Position{X: 0, Y: 0},
			},
			{
				ID:          "node_if",
				Name:        "Check Condition",
				Type:        "deskmation.if",
				TypeVersion: 1,
				Position:    model.Position{X: 200, Y: 0},
				Parameters: map[string]interface{}{
					"field":     "triggered",
					"operation": "equals",
					"value":     "true",
				},
			},
			{
				ID:          "node_true_action",
				Name:        "HTTP On True",
				Type:        "deskmation.httpRequest",
				TypeVersion: 1,
				Position:    model.Position{X: 400, Y: -100},
				Parameters: map[string]interface{}{
					"url": server.URL,
				},
			},
			{
				ID:          "node_false_action",
				Name:        "Action On False",
				Type:        "deskmation.httpRequest",
				TypeVersion: 1,
				Position:    model.Position{X: 400, Y: 100},
			},
		},
		Connections: model.Connections{
			"node_start": {
				"main": {
					{
						{Node: "node_if", Type: "main", Index: 0},
					},
				},
			},
			"node_if": {
				"main": {
					// Output 0 (True) nối tới node_true_action
					{
						{Node: "node_true_action", Type: "main", Index: 0},
					},
					// Output 1 (False) nối tới node_false_action
					{
						{Node: "node_false_action", Type: "main", Index: 0},
					},
				},
			},
		},
	}

	result, err := engine.Execute(context.Background(), wf)
	if err != nil {
		t.Fatalf("Engine execute failed: %v", err)
	}

	if result.Status != "success" {
		t.Fatalf("Expected status success, got %s: %s", result.Status, result.Error)
	}

	// Kiểm tra: node_true_action PHẢI ĐƯỢC CHẠY
	if _, ok := result.NodeResults["node_true_action"]; !ok {
		t.Errorf("Expected node_true_action to have executed, but it was skipped")
	}

	// Kiểm tra: node_false_action KHÔNG ĐƯỢC CHẠY (vì điều kiện true)
	if res, ok := result.NodeResults["node_false_action"]; !ok || res.Status != "skipped" {
		t.Errorf("Expected node_false_action to be skipped, but it was executed")
	}
}

func TestExpressionFailureKeepsDestinationFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	wf := &model.Workflow{ID: "test", Nodes: []model.Node{{ID: "write", Type: "deskmation.fileSystem", Parameters: map[string]interface{}{
		"operation": "write", "filePath": path, "content": "Updated {{ missingValue() }}",
	}}}}
	result, _ := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if result.Status != "error" || !strings.Contains(result.Error, "Expression") {
		t.Fatalf("An expression error must stop the write: %+v", result)
	}
	stored, err := os.ReadFile(path)
	if err != nil || string(stored) != "original" {
		t.Fatal("The destination file must stay unchanged")
	}
}

func TestExpressionFailureStopsHTTPRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	wf := &model.Workflow{ID: "test", Nodes: []model.Node{{ID: "request", Type: "deskmation.httpRequest", Parameters: map[string]interface{}{
		"url": server.URL, "method": "POST", "sendBody": true, "body": "Updated {{ missingValue() }}",
	}}}}
	result, _ := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if result.Status != "error" || !strings.Contains(result.Error, "Expression") || requests.Load() != 0 {
		t.Fatalf("An expression error must stop the request: %+v, %d requests", result, requests.Load())
	}
}

func TestEngineContextCancellation(t *testing.T) {
	registry := nodes.DefaultRegistry()
	engine := NewEngine(registry)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	wf := &model.Workflow{
		ID:   "test_wf_cancel",
		Name: "Cancelled Workflow",
		Nodes: []model.Node{
			{ID: "node_1", Name: "Start", Type: "deskmation.manualTrigger"},
		},
	}

	res, err := engine.Execute(ctx, wf)
	if err == nil {
		t.Fatal("Expected error on cancelled context, got nil")
	}
	if res.Status != "cancelled" {
		t.Errorf("Expected status 'cancelled', got '%s'", res.Status)
	}
}

type mockCredResolver struct {
	creds map[string]*model.Credential
}

func (m *mockCredResolver) GetCredential(id string) (*model.Credential, error) {
	c, ok := m.creds[id]
	if !ok {
		return nil, fmt.Errorf("credential not found")
	}
	return c, nil
}

func TestEngineCredentialResolution(t *testing.T) {
	registry := nodes.DefaultRegistry()
	engine := NewEngine(registry)

	resolver := &mockCredResolver{
		creds: map[string]*model.Credential{
			"cred_1": {
				ID:   "cred_1",
				Name: "Test Token",
				Type: "httpBearerAuth",
				Data: map[string]interface{}{"token": "tok_xyz"},
			},
		},
	}
	engine.SetCredentialResolver(resolver)

	wf := &model.Workflow{
		ID:   "test_wf_cred",
		Name: "Cred Workflow",
		Nodes: []model.Node{
			{
				ID:          "node_1",
				Name:        "Start",
				Type:        "deskmation.manualTrigger",
				Credentials: map[string]string{"httpBearerAuth": "cred_1"},
			},
		},
	}

	res, err := engine.Execute(context.Background(), wf)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if res.Status != "success" {
		t.Errorf("Expected success, got %s", res.Status)
	}
}
