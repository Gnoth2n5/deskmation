package sqlutil

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"deskmation/internal/model"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestDatabaseServices(t *testing.T) {
	for _, service := range []struct{ name, driver, environment, nodeType string }{
		{"PostgreSQL", "pgx", "DESKMATION_POSTGRES_URL", "deskmation.postgres"},
		{"MySQL", "mysql", "DESKMATION_MYSQL_DSN", "deskmation.mysql"},
	} {
		t.Run(service.name, func(t *testing.T) {
			connection := os.Getenv(service.environment)
			if connection == "" {
				t.Skip("Set the disposable database connection to run this check")
			}
			db, err := sql.Open(service.driver, connection)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := db.PingContext(ctx); err != nil {
				t.Fatal(err)
			}
			if _, err := db.ExecContext(ctx, "CREATE TABLE deskmation_acceptance (id INT PRIMARY KEY, value VARCHAR(255))"); err != nil {
				t.Fatal(err)
			}
			defer db.ExecContext(context.Background(), "DROP TABLE deskmation_acceptance")
			current := &model.Node{Type: service.nodeType, Parameters: map[string]interface{}{"operation": "insert", "table": "deskmation_acceptance", "queryBatching": "transaction"}}
			items := []model.Item{{JSON: map[string]interface{}{"id": 1, "value": "O'Reilly"}}, {JSON: map[string]interface{}{"id": 1, "value": "duplicate"}}}
			if _, err := Run(ctx, nil, current, items, db); err == nil {
				t.Fatal("duplicate keys must fail the transaction")
			}
			var count int
			if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM deskmation_acceptance").Scan(&count); err != nil || count != 0 {
				t.Fatalf("transaction did not roll back: %d, %v", count, err)
			}
			if _, err := Run(ctx, nil, current, items[:1], db); err != nil {
				t.Fatal(err)
			}
			current.Parameters = map[string]interface{}{"operation": "select", "table": "deskmation_acceptance", "where": `{"id":1}`}
			output, err := Run(ctx, nil, current, nil, db)
			if err != nil || len(output[0]) != 1 || output[0][0].JSON["value"] != "O'Reilly" {
				t.Fatalf("bound values changed: %+v, %v", output, err)
			}
			placeholder := "?"
			if service.driver == "pgx" {
				placeholder = "$1"
			}
			current.Parameters = map[string]interface{}{"query": "SELECT value FROM deskmation_acceptance WHERE id = " + placeholder, "queryParameters": "[1]"}
			if _, err := Run(ctx, nil, current, nil, db); err != nil {
				t.Fatal(err)
			}
		})
	}
}
