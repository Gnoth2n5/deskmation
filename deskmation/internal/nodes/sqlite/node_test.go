package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestSQLiteNode_Descriptor(t *testing.T) {
	node := &SQLiteNode{}
	desc := node.Descriptor()
	if desc.Type != "deskmation.sqlite" {
		t.Fatalf("Expected type deskmation.sqlite, got %s", desc.Type)
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0] != "main" {
		t.Fatalf("Expected main output, got %v", desc.Outputs)
	}
}

func TestSQLiteNode_Execute(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "deskmation-sqlite-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	dbFile := filepath.Join(tmpDir, "test.db")
	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &SQLiteNode{}

	// 1. Create table
	createNode := &model.Node{
		ID:   "n1",
		Type: "deskmation.sqlite",
		Parameters: map[string]interface{}{
			"databasePath": dbFile,
			"query":        "CREATE TABLE products (id INTEGER PRIMARY KEY, title TEXT, price REAL);",
		},
	}
	res, err := nodeRunner.Execute(ctx, execCtx, createNode, nil)
	if err != nil {
		t.Fatalf("Create table failed: %v", err)
	}
	if len(res) != 1 || len(res[0]) != 1 || res[0][0].JSON["success"] != true {
		t.Fatalf("Expected success for CREATE TABLE: %v", res)
	}

	// 2. Insert items
	insertNode := &model.Node{
		ID:   "n2",
		Type: "deskmation.sqlite",
		Parameters: map[string]interface{}{
			"databasePath": dbFile,
			"query":        "INSERT INTO products (title, price) VALUES ('Book', 19.99), ('Pen', 2.5);",
		},
	}
	insertRes, err := nodeRunner.Execute(ctx, execCtx, insertNode, nil)
	if err != nil {
		t.Fatalf("Insert failed: %v", err)
	}
	if insertRes[0][0].JSON["rowsAffected"].(int64) != 2 {
		t.Fatalf("Expected 2 rows affected, got %v", insertRes[0][0].JSON["rowsAffected"])
	}

	// 3. Select with expressions
	selectNode := &model.Node{
		ID:   "n3",
		Type: "deskmation.sqlite",
		Parameters: map[string]interface{}{
			"databasePath": dbFile,
			"query":        "SELECT * FROM products WHERE title = '{{ $json.searchTitle }}'",
		},
	}
	queryItems := []model.Item{
		{JSON: map[string]interface{}{"searchTitle": "Book"}},
	}
	selectRes, err := nodeRunner.Execute(ctx, execCtx, selectNode, queryItems)
	if err != nil {
		t.Fatalf("Select failed: %v", err)
	}
	if len(selectRes[0]) != 1 {
		t.Fatalf("Expected 1 row returned, got %d", len(selectRes[0]))
	}
	if selectRes[0][0].JSON["title"] != "Book" {
		t.Errorf("Expected title Book, got %v", selectRes[0][0].JSON["title"])
	}
}

func TestSQLiteNode_MissingDatabasePath(t *testing.T) {
	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &SQLiteNode{}

	node := &model.Node{
		ID:   "n1",
		Type: "deskmation.sqlite",
		Parameters: map[string]interface{}{
			"query": "SELECT 1;",
		},
	}
	_, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err == nil {
		t.Fatalf("Expected error for missing databasePath, got nil")
	}
}

