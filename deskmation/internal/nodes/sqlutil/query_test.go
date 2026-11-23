package sqlutil

import (
	"context"
	"database/sql"
	"deskmation/internal/model"
	_ "modernc.org/sqlite"
	"path/filepath"
	"testing"
)

func TestBoundValuesAndCRUD(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "query.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	current := &model.Node{Type: "deskmation.sqlite", Parameters: map[string]interface{}{"query": "INSERT INTO items(id,name) VALUES(?,?)", "queryParameters": `[1,"O'Reilly"]`}}
	if _, err := Run(ctx, nil, current, nil, db); err != nil {
		t.Fatal(err)
	}
	current.Parameters = map[string]interface{}{"operation": "upsert", "table": "items", "data": `{"id":1,"name":"updated"}`, "conflictColumns": "id"}
	if _, err := Run(ctx, nil, current, nil, db); err != nil {
		t.Fatal(err)
	}
	current.Parameters = map[string]interface{}{"operation": "select", "table": "items", "where": `{"id":1}`}
	rows, err := Run(ctx, nil, current, nil, db)
	if err != nil || len(rows[0]) != 1 || rows[0][0].JSON["name"] != "updated" {
		t.Fatalf("query result mismatch: %+v, %v", rows, err)
	}
	current.Parameters = map[string]interface{}{"operation": "delete", "table": "items"}
	if _, err := Run(ctx, nil, current, nil, db); err == nil {
		t.Fatal("delete must require a filter")
	}
}

func TestSelectIgnoresInactiveWriteData(t *testing.T) {
	current := &model.Node{Type: "deskmation.sqlite", Parameters: map[string]interface{}{"operation": "select", "table": "items", "data": "{{ missingValue() }}"}}
	query, _, err := buildQuery(current, model.Item{}, nil, nil)
	if err != nil || query == "" {
		t.Fatalf("Select must ignore write data: %v", err)
	}
}

func TestTransactionRollsBackASecondItemFailure(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "transaction.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE items(id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	current := &model.Node{Type: "deskmation.sqlite", Parameters: map[string]interface{}{"query": "INSERT INTO items(id) VALUES(?)", "queryParameters": `["{{ $json.id }}"]`, "queryBatching": "transaction"}}
	_, err = Run(context.Background(), nil, current, []model.Item{{JSON: map[string]interface{}{"id": 1}}, {JSON: map[string]interface{}{"id": 1}}}, db)
	if err == nil {
		t.Fatal("the duplicate item must fail")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM items").Scan(&count); err != nil || count != 0 {
		t.Fatalf("transaction was not rolled back: %d, %v", count, err)
	}
}
