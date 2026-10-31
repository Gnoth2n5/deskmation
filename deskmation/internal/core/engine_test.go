package core

import (
	"context"
	"testing"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

func TestEngineDAGWithIfCondition(t *testing.T) {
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
					"url": "https://httpbin.org/json",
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
	if _, ok := result.NodeResults["node_false_action"]; ok {
		t.Errorf("Expected node_false_action to be skipped, but it was executed")
	}
}
