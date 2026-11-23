package core

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

type databaseCredentialReader struct{ credential *model.Credential }

func (r databaseCredentialReader) GetCredential(string) (*model.Credential, error) {
	return r.credential, nil
}

func TestSQLiteConnectionWorksAcrossWorkflows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE items (value TEXT); INSERT INTO items VALUES('shared')"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	engine := NewEngine(nodes.DefaultRegistry())
	engine.SetCredentialResolver(databaseCredentialReader{&model.Credential{ID: "shared", Type: "sqliteConnection", Data: map[string]interface{}{"databasePath": path}}})
	for _, id := range []string{"first", "second"} {
		workflow := &model.Workflow{ID: id, Nodes: []model.Node{{ID: "query", Type: "deskmation.sqlite", Credentials: map[string]string{"sqliteConnection": "shared"}, Parameters: map[string]interface{}{"connectionMode": "credential", "query": "SELECT value FROM items"}}}}
		result, err := engine.Execute(context.Background(), workflow)
		if err != nil || result.Status != "success" || result.OutputData[0].JSON["value"] != "shared" {
			t.Fatalf("The shared connection failed: %+v, %v", result, err)
		}
	}
}
