package postgres

import (
	"context"
	"strings"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestPostgresNode_Descriptor(t *testing.T) {
	node := &PostgresNode{}
	desc := node.Descriptor()
	if desc.Type != "deskmation.postgres" {
		t.Fatalf("Expected type deskmation.postgres, got %s", desc.Type)
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0] != "main" {
		t.Fatalf("Expected main output, got %v", desc.Outputs)
	}
}

func TestBuildConnectionString_Defaults(t *testing.T) {
	node := &model.Node{
		ID:         "pg-1",
		Parameters: map[string]interface{}{},
	}
	connStr, err := BuildConnectionString(nil, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expectedPrefix := "postgres://postgres@localhost:5432/postgres?sslmode=disable"
	if connStr != expectedPrefix {
		t.Errorf("Expected %s, got %s", expectedPrefix, connStr)
	}
}

func TestBuildConnectionString_CustomWithSpecialChars(t *testing.T) {
	node := &model.Node{
		ID: "pg-2",
		Parameters: map[string]interface{}{
			"host":     "db.example.com",
			"port":     5433,
			"database": "my_app",
			"user":     "admin_user",
			"password": "p@ss:word/with#special",
			"sslMode":  "require",
		},
	}
	connStr, err := BuildConnectionString(nil, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !strings.Contains(connStr, "db.example.com:5433") {
		t.Errorf("Expected host and port in %s", connStr)
	}
	if !strings.Contains(connStr, "sslmode=require") {
		t.Errorf("Expected sslmode=require in %s", connStr)
	}
	if !strings.Contains(connStr, "my_app") {
		t.Errorf("Expected my_app in %s", connStr)
	}
}

func TestBuildConnectionString_WithCredential(t *testing.T) {
	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("pg-cred-1", map[string]interface{}{
		"host":     "postgres.cloud.net",
		"port":     "6543",
		"database": "prod",
		"user":     "app",
		"password": "secret",
		"sslMode":  "verify-full",
	})

	node := &model.Node{
		ID: "pg-3",
		Credentials: map[string]string{
			"postgresAuth": "pg-cred-1",
		},
		Parameters: map[string]interface{}{
			"query": "SELECT 1;",
		},
	}

	connStr, err := BuildConnectionString(execCtx, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !strings.Contains(connStr, "postgres.cloud.net:6543") || !strings.Contains(connStr, "sslmode=verify-full") {
		t.Errorf("Unexpected connection string: %s", connStr)
	}
}

func TestBuildConnectionString_DirectURL(t *testing.T) {
	node := &model.Node{
		ID: "pg-4",
		Parameters: map[string]interface{}{
			"connectionString": "postgres://usr:pwd@remote:5432/db?sslmode=disable",
		},
	}

	connStr, err := BuildConnectionString(nil, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if connStr != "postgres://usr:pwd@remote:5432/db?sslmode=disable" {
		t.Errorf("Expected raw connection string, got %s", connStr)
	}
}

func TestPostgresNode_ConnectionFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	nodeRunner := &PostgresNode{}
	node := &model.Node{
		ID: "pg-err",
		Parameters: map[string]interface{}{
			"host":    "127.0.0.1",
			"port":    54329, // Unused port
			"query":   "SELECT 1;",
			"sslMode": "disable",
		},
	}

	_, err := nodeRunner.Execute(ctx, nil, node, nil)
	if err == nil {
		t.Fatalf("Expected connection error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to connect to postgres") {
		t.Errorf("Expected 'failed to connect to postgres' error, got %v", err)
	}
}

