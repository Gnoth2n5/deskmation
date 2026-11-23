package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/nodes/mysql"
	"deskmation/internal/nodes/postgres"
	mydriver "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

func CredentialType(nodeType string) string {
	switch nodeType {
	case "deskmation.postgres":
		return "postgresAuth"
	case "deskmation.mysql":
		return "mysqlAuth"
	case "deskmation.sqlite":
		return "sqliteConnection"
	default:
		return ""
	}
}

func Test(ctx context.Context, credential *model.Credential) error {
	if credential == nil || credential.Data == nil {
		return fmt.Errorf("Connection settings are missing. Enter the connection details.")
	}
	if credential.Type == "postgresAuth" || credential.Type == "mysqlAuth" {
		if connection, _ := credential.Data["connectionString"].(string); strings.TrimSpace(connection) == "" {
			if err := validatePort(credential.Data["port"]); err != nil {
				return err
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	timeout := time.Until(deadline)
	if timeout <= 0 {
		return fmt.Errorf("Connection test was canceled. Try again.")
	}
	execution := model.NewExecutionContext(nil)
	execution.SetCredential("test", credential.Data)
	current := &model.Node{Credentials: map[string]string{credential.Type: "test"}, Parameters: map[string]interface{}{"connectionMode": "credential"}}
	var db *sql.DB
	var err error
	switch credential.Type {
	case "postgresAuth":
		connection, buildErr := postgres.BuildConnectionString(execution, current, model.Item{}, nil)
		if buildErr != nil {
			return fmt.Errorf("Connection settings are invalid. Check the PostgreSQL settings.")
		}
		config, parseErr := pgx.ParseConfig(connection)
		if parseErr != nil {
			return fmt.Errorf("Connection settings are invalid. Check the PostgreSQL settings.")
		}
		config.ConnectTimeout = timeout
		db = stdlib.OpenDB(*config)
	case "mysqlAuth":
		connection, buildErr := mysql.BuildDSN(execution, current, model.Item{}, nil)
		if buildErr != nil {
			return fmt.Errorf("Connection settings are invalid. Check the MySQL settings.")
		}
		config, parseErr := mydriver.ParseDSN(connection)
		if parseErr != nil {
			return fmt.Errorf("Connection settings are invalid. Check the MySQL settings.")
		}
		config.Timeout, config.ReadTimeout, config.WriteTimeout = timeout, timeout, timeout
		connector, connectErr := mydriver.NewConnector(config)
		if connectErr != nil {
			return fmt.Errorf("Connection settings are invalid. Check the MySQL settings.")
		}
		db = sql.OpenDB(connector)
	case "sqliteConnection":
		path, _ := credential.Data["databasePath"].(string)
		info, statErr := os.Stat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("The SQLite file is unavailable. Select an existing database file.")
		}
		path, err = filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("The SQLite path is invalid. Select an existing database file.")
		}
		location := url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: "mode=ro"}
		db, err = sql.Open("sqlite", location.String())
	default:
		return fmt.Errorf("Database type is unsupported. Select PostgreSQL, MySQL, or SQLite.")
	}
	if err != nil {
		return fmt.Errorf("Connection failed. Check the database settings and try again.")
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if credential.Type == "sqliteConnection" {
		var version int
		err = db.QueryRowContext(ctx, "PRAGMA schema_version").Scan(&version)
	} else {
		err = db.PingContext(ctx)
	}
	if err != nil {
		return fmt.Errorf("Connection failed. Check the server, database, login, and SSL settings.")
	}
	return nil
}

func FromNode(current *model.Node, saved *model.Credential) (*model.Credential, error) {
	if current == nil || CredentialType(current.Type) == "" {
		return nil, fmt.Errorf("Select a database node to save its connection.")
	}
	kind := CredentialType(current.Type)
	execution := model.NewExecutionContext(nil)
	data := map[string]interface{}{}
	if saved != nil {
		if saved.Type != kind {
			return nil, fmt.Errorf("The saved connection has a different database type. Select a matching connection.")
		}
		data = saved.Data
		execution.SetCredential(saved.ID, data)
	}
	mode, _ := current.Parameters["connectionMode"].(string)
	keys := []string{"host", "port", "database", "user", "password", "sslMode", "tlsMode", "databasePath"}
	connection, _ := current.Parameters["connectionString"].(string)
	if connection != "" && (mode == "" || mode == "url") {
		keys = []string{"connectionString"}
	}
	if connection == "" && mode != "fields" {
		if savedURL, _ := data["connectionString"].(string); savedURL != "" {
			keys = nil
		}
	}
	for _, key := range keys {
		if mode == "credential" || key != "connectionString" && mode == "" && strings.TrimSpace(fmt.Sprint(data[key])) != "" && data[key] != nil {
			continue
		}
		if value, ok := current.Parameters[key].(string); ok && strings.Contains(value, "{{") {
			return nil, fmt.Errorf("This connection uses workflow expressions. Enter fixed values before saving a shared connection.")
		}
	}
	profile := &model.Credential{Name: current.Name, Type: kind, Data: map[string]interface{}{}}
	var err error
	switch kind {
	case "postgresAuth":
		profile.Data["connectionString"], err = postgres.BuildConnectionString(execution, current, model.Item{}, nil)
	case "mysqlAuth":
		profile.Data["connectionString"], err = mysql.BuildDSN(execution, current, model.Item{}, nil)
	case "sqliteConnection":
		path, _ := current.Parameters["databasePath"].(string)
		if mode == "credential" || path == "" {
			if value, ok := data["databasePath"].(string); ok {
				path = value
			}
		}
		if strings.TrimSpace(path) == "" {
			return nil, fmt.Errorf("Database path is empty. Select a SQLite database file.")
		}
		profile.Data["databasePath"] = path
	}
	if err != nil {
		return nil, fmt.Errorf("Connection settings are invalid. Check the node connection settings.")
	}
	return profile, nil
}

func validatePort(value interface{}) error {
	if value == nil {
		return nil
	}
	port, err := strconv.Atoi(fmt.Sprint(value))
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("Port is invalid. Enter a whole number from 1 to 65,535.")
	}
	return nil
}
