package database

import (
	"context"
	"database/sql"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestSQLiteConnectionDoesNotCreateFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	credential := &model.Credential{Type: "sqliteConnection", Data: map[string]interface{}{"databasePath": path}}
	if err := Test(context.Background(), credential); err == nil {
		t.Fatal("A test must require an existing file")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("A test must not create a database")
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE items (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err := Test(context.Background(), credential); err != nil {
		t.Fatal(err)
	}
}

func TestNodeConnectionKeepsEffectiveSettings(t *testing.T) {
	current := &model.Node{Type: "deskmation.postgres", Name: "Shared", Credentials: map[string]string{"postgresAuth": "saved"}, Parameters: map[string]interface{}{"host": "inline.example", "database": "work", "user": "user"}}
	saved := &model.Credential{ID: "saved", Type: "postgresAuth", Data: map[string]interface{}{"host": "saved.example", "password": "test-password"}}
	credential, err := FromNode(current, saved)
	if err != nil {
		t.Fatal(err)
	}
	value, _ := credential.Data["connectionString"].(string)
	if !strings.Contains(value, "saved.example") || !strings.Contains(value, "/work") || !strings.Contains(value, "test-password") {
		t.Fatal("Conversion must keep credential priority and inline fallback")
	}
	current.Parameters["host"] = "{{ $json.host }}"
	current.Parameters["connectionMode"] = "fields"
	if _, err := FromNode(current, saved); err == nil {
		t.Fatal("Workflow expressions must not become fixed shared settings")
	}
}

func TestInvalidConnectionSettingsReturnNoSecrets(t *testing.T) {
	credential := &model.Credential{Type: "postgresAuth", Data: map[string]interface{}{"connectionString": "postgres://user:test-password@invalid port/database"}}
	err := Test(context.Background(), credential)
	if err == nil || strings.Contains(err.Error(), "test-password") {
		t.Fatal("Parser errors must use a safe connection message")
	}
	credential.Data = map[string]interface{}{"port": 65536}
	if err := Test(context.Background(), credential); err == nil {
		t.Fatal("Ports must stay in range")
	}
}

func TestConnectionHandshakeHonorsDeadline(t *testing.T) {
	for _, kind := range []string{"postgresAuth", "mysqlAuth"} {
		t.Run(kind, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			done := make(chan struct{})
			defer close(done)
			go func() {
				connection, err := listener.Accept()
				if err != nil {
					return
				}
				defer connection.Close()
				<-done
			}()
			connection := "postgres://reader@" + listener.Addr().String() + "/test?sslmode=disable"
			if kind == "mysqlAuth" {
				connection = "reader@tcp(" + listener.Addr().String() + ")/test"
			}
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			start := time.Now()
			if err := Test(ctx, &model.Credential{Type: kind, Data: map[string]interface{}{"connectionString": connection}}); err == nil || time.Since(start) > time.Second {
				t.Fatal("A stalled handshake must stop at the connection deadline")
			}
		})
	}
}
