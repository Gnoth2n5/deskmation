package mysql

import (
	"context"
	"strings"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestMySQLNode_Descriptor(t *testing.T) {
	node := &MySQLNode{}
	desc := node.Descriptor()
	if desc.Type != "deskmation.mysql" {
		t.Fatalf("Expected type deskmation.mysql, got %s", desc.Type)
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0] != "main" {
		t.Fatalf("Expected main output, got %v", desc.Outputs)
	}
}

func TestBuildDSN_Defaults(t *testing.T) {
	node := &model.Node{
		ID:         "mysql-1",
		Parameters: map[string]interface{}{},
	}
	dsn, err := BuildDSN(nil, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := "root@tcp(localhost:3306)/?parseTime=true"
	if dsn != expected {
		t.Errorf("Expected %s, got %s", expected, dsn)
	}
}

func TestBuildDSN_Custom(t *testing.T) {
	node := &model.Node{
		ID: "mysql-2",
		Parameters: map[string]interface{}{
			"host":     "mysql.internal",
			"port":     3307,
			"database": "store_db",
			"user":     "shop_admin",
			"password": "secret_password",
		},
	}
	dsn, err := BuildDSN(nil, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := "shop_admin:secret_password@tcp(mysql.internal:3307)/store_db?parseTime=true"
	if dsn != expected {
		t.Errorf("Expected %s, got %s", expected, dsn)
	}
}

func TestBuildDSN_WithCredential(t *testing.T) {
	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("mysql-cred-1", map[string]interface{}{
		"host":     "db.prod",
		"port":     "3306",
		"database": "billing",
		"user":     "billing_user",
		"password": "pwd",
	})

	node := &model.Node{
		ID: "mysql-3",
		Credentials: map[string]string{
			"mysqlAuth": "mysql-cred-1",
		},
		Parameters: map[string]interface{}{
			"query": "SELECT 1;",
		},
	}

	dsn, err := BuildDSN(execCtx, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := "billing_user:pwd@tcp(db.prod:3306)/billing?parseTime=true"
	if dsn != expected {
		t.Errorf("Expected %s, got %s", expected, dsn)
	}
}

func TestBuildDSN_DirectString(t *testing.T) {
	node := &model.Node{
		ID: "mysql-4",
		Parameters: map[string]interface{}{
			"connectionString": "user:pass@tcp(192.168.1.50:3306)/app?charset=utf8mb4",
		},
	}

	dsn, err := BuildDSN(nil, node, model.Item{}, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if dsn != "user:pass@tcp(192.168.1.50:3306)/app?charset=utf8mb4" {
		t.Errorf("Expected raw DSN, got %s", dsn)
	}
}

func TestMySQLNode_ConnectionFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	nodeRunner := &MySQLNode{}
	node := &model.Node{
		ID: "mysql-err",
		Parameters: map[string]interface{}{
			"host":  "127.0.0.1",
			"port":  33069, // Unused port
			"query": "SELECT 1;",
		},
	}

	_, err := nodeRunner.Execute(ctx, nil, node, nil)
	if err == nil {
		t.Fatalf("Expected connection error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to connect to mysql") {
		t.Errorf("Expected 'failed to connect to mysql' error, got %v", err)
	}
}

