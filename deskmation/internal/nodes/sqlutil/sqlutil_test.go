package sqlutil

import (
	"context"
	"database/sql"
	"testing"

	"deskmation/internal/model"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test db: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			age INTEGER,
			active BOOLEAN
		);
		INSERT INTO users (name, age, active) VALUES ('Alice', 30, 1), ('Bob', 25, 0);
	`)
	if err != nil {
		t.Fatalf("Failed to seed test db: %v", err)
	}
	return db
}

func TestIsQuery(t *testing.T) {
	cases := []struct {
		sql      string
		expected bool
	}{
		{"SELECT * FROM users", true},
		{"select id from users", true},
		{"  SELECT count(*) FROM users  ", true},
		{"-- comment\nSELECT 1", true},
		{"/* comment */ PRAGMA table_info(users)", true},
		{"SHOW TABLES", true},
		{"EXPLAIN SELECT 1", true},
		{"WITH cte AS (SELECT 1) SELECT * FROM cte", true},
		{"INSERT INTO users (name) VALUES ('Charlie') RETURNING id", true},
		{"INSERT INTO users (name) VALUES ('Charlie')", false},
		{"UPDATE users SET name = 'Alice2'", false},
		{"DELETE FROM users WHERE id = 1", false},
		{"CREATE TABLE test (id INT)", false},
		{"DROP TABLE test", false},
	}

	for _, c := range cases {
		if got := IsQuery(c.sql); got != c.expected {
			t.Errorf("IsQuery(%q) = %v; want %v", c.sql, got, c.expected)
		}
	}
}

func TestExecuteQueryOrExec(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	ctx := context.Background()

	// 1. SELECT query
	items, err := ExecuteQueryOrExec(ctx, db, "SELECT id, name, age FROM users ORDER BY id ASC")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(items))
	}
	if items[0].JSON["name"] != "Alice" {
		t.Errorf("Expected first user to be Alice, got %v", items[0].JSON["name"])
	}

	// 2. INSERT statement
	res, err := ExecuteQueryOrExec(ctx, db, "INSERT INTO users (name, age, active) VALUES ('Dave', 40, 1)")
	if err != nil {
		t.Fatalf("Insert failed: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("Expected 1 result item, got %d", len(res))
	}
	if res[0].JSON["rowsAffected"].(int64) != 1 {
		t.Errorf("Expected 1 row affected, got %v", res[0].JSON["rowsAffected"])
	}
	if res[0].JSON["success"] != true {
		t.Errorf("Expected success = true")
	}

	// 3. RETURNING query
	retItems, err := ExecuteQueryOrExec(ctx, db, "INSERT INTO users (name, age, active) VALUES ('Eve', 22, 1) RETURNING name, age")
	if err != nil {
		t.Fatalf("Insert returning failed: %v", err)
	}
	if len(retItems) != 1 || retItems[0].JSON["name"] != "Eve" {
		t.Errorf("Expected returning Eve, got %v", retItems)
	}
}

func TestRun_WithExpressionsAndMultiItems(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})

	node := &model.Node{
		ID:   "sql-1",
		Type: "deskmation.sqlite",
		Parameters: map[string]interface{}{
			"query": "SELECT * FROM users WHERE name = '{{ $json.targetName }}'",
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"targetName": "Alice"}},
		{JSON: map[string]interface{}{"targetName": "Bob"}},
	}

	outputs, err := Run(ctx, execCtx, node, inputItems, db)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if len(outputs) != 1 {
		t.Fatalf("Expected 1 output port, got %d", len(outputs))
	}

	res := outputs[0]
	if len(res) != 2 {
		t.Fatalf("Expected 2 result items, got %d", len(res))
	}
	if res[0].JSON["name"] != "Alice" || res[1].JSON["name"] != "Bob" {
		t.Errorf("Expected Alice and Bob, got %v and %v", res[0].JSON["name"], res[1].JSON["name"])
	}
}

