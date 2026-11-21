package expr

import (
	"context"
	"errors"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestEvaluateString(t *testing.T) {
	item := model.Item{
		JSON: map[string]interface{}{
			"id":     101,
			"name":   "Alice Wonderland",
			"active": true,
			"user": map[string]interface{}{
				"email": "alice@example.com",
			},
			"price": 50,
		},
	}
	allItems := []model.Item{item}

	wf := &model.Workflow{
		Nodes: []model.Node{
			{ID: "node_start", Name: "Start Node"},
		},
	}
	execCtx := model.NewExecutionContext(wf)
	execCtx.SetNodeOutput("node_start", [][]model.Item{
		{{JSON: map[string]interface{}{"apiKey": "sk_live_999"}}},
	})

	tests := []struct {
		name     string
		tmpl     string
		expected string
	}{
		{
			name:     "Static String Without Expressions",
			tmpl:     "https://api.example.com/data",
			expected: "https://api.example.com/data",
		},
		{
			name:     "Simple Property Lookup",
			tmpl:     "ID is {{ $json.id }}",
			expected: "ID is 101",
		},
		{
			name:     "Nested Property Lookup",
			tmpl:     "Email: {{ $json.user.email }}",
			expected: "Email: alice@example.com",
		},
		{
			name:     "JavaScript Methods",
			tmpl:     "HELLO {{ $json.name.toUpperCase() }}",
			expected: "HELLO ALICE WONDERLAND",
		},
		{
			name:     "Ternary Operator",
			tmpl:     "Status: {{ $json.active ? 'ACTIVE' : 'INACTIVE' }}",
			expected: "Status: ACTIVE",
		},
		{
			name:     "Arithmetic Math",
			tmpl:     "Total: {{ $json.price * 2 }}",
			expected: "Total: 100",
		},
		{
			name:     "Embedded in URL with Multiple Expressions",
			tmpl:     "https://api.example.com/users/{{ $json.id }}/profile?name={{ $json.name.split(' ')[0] }}",
			expected: "https://api.example.com/users/101/profile?name=Alice",
		},
		{
			name:     "Input All Length",
			tmpl:     "Count: {{ $input.all().length }}",
			expected: "Count: 1",
		},
		{
			name:     "Access Node Output by Name",
			tmpl:     "Bearer {{ $node['Start Node'].json.apiKey }}",
			expected: "Bearer sk_live_999",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EvaluateString(tt.tmpl, item, allItems, execCtx)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if got != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, got)
			}
		})
	}
}

func TestExpressionUsesExecutionDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	execution := model.NewExecutionContext(&model.Workflow{})
	execution.Context = ctx
	done := make(chan error, 1)
	go func() {
		_, err := EvaluateValue("{{ (() => { while (true) {} })() }}", model.Item{}, nil, execution)
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Expected the execution deadline error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("The expression did not stop at the execution deadline")
	}
}

func TestExpressionHasDefaultTimeLimit(t *testing.T) {
	_, err := EvaluateString("{{ (() => { while (true) {} })() }}", model.Item{}, nil, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Expected the expression time limit error: %v", err)
	}
}

func TestEvaluateValue_RawObject(t *testing.T) {
	item := model.Item{
		JSON: map[string]interface{}{
			"id":   555,
			"role": "admin",
		},
	}

	rawExpr := "{{ ({ id: $json.id, role: $json.role.toUpperCase() }) }}"
	val, err := EvaluateValue(rawExpr, item, []model.Item{item}, nil)
	if err != nil {
		t.Fatalf("EvaluateValue failed: %v", err)
	}

	m, ok := val.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map[string]interface{}, got %T (%v)", val, val)
	}

	if m["id"] != int64(555) {
		t.Errorf("Expected id 555, got %v", m["id"])
	}
	if m["role"] != "ADMIN" {
		t.Errorf("Expected role 'ADMIN', got %v", m["role"])
	}
}
