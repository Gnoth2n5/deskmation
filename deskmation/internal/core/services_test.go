package core

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"deskmation/internal/vault"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestDatabaseNodesUseSavedCredentials(t *testing.T) {
	for _, service := range []struct{ driver, environment, nodeType, credentialType string }{
		{"pgx", "DESKMATION_POSTGRES_URL", "deskmation.postgres", "postgresAuth"},
		{"mysql", "DESKMATION_MYSQL_DSN", "deskmation.mysql", "mysqlAuth"},
	} {
		t.Run(service.nodeType, func(t *testing.T) {
			connection := os.Getenv(service.environment)
			if connection == "" {
				t.Skip("Set a disposable database connection to run this check")
			}
			store, err := storage.NewStorage(filepath.Join(t.TempDir(), "credentials.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			key := make([]byte, 32)
			if _, err := rand.Read(key); err != nil {
				t.Fatal(err)
			}
			cipher, err := vault.NewVault(key)
			if err != nil {
				t.Fatal(err)
			}
			store.SetVault(cipher)
			if err := store.SaveCredential(&model.Credential{ID: "database", Name: "Test database", Type: service.credentialType, Data: map[string]interface{}{"connectionString": connection}}); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open(service.driver, connection)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec("CREATE TABLE deskmation_node_acceptance (id INT PRIMARY KEY, value VARCHAR(255))"); err != nil {
				t.Fatal(err)
			}
			defer db.Exec("DROP TABLE deskmation_node_acceptance")
			if _, err := db.Exec("INSERT INTO deskmation_node_acceptance VALUES (1, 'sample')"); err != nil {
				t.Fatal(err)
			}
			placeholder := "?"
			if service.driver == "pgx" {
				placeholder = "$1"
			}
			wf := &model.Workflow{ID: "database", Nodes: []model.Node{{ID: "query", Type: service.nodeType, Parameters: map[string]interface{}{"query": "SELECT value FROM deskmation_node_acceptance WHERE id = " + placeholder, "queryParameters": "[1]"}, Credentials: map[string]string{service.credentialType: "database"}}}}
			engine := NewEngine(nodes.DefaultRegistry())
			engine.SetCredentialResolver(store)
			result, err := engine.Run(context.Background(), wf, RunOptions{Manual: true})
			if err != nil || result.Status != "success" || result.NodeResults["query"].Data[0][0].JSON["value"] != "sample" {
				t.Fatalf("saved credential did not run the query: %+v, %v", result, err)
			}
		})
	}
}
