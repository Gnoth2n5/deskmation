package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/nodes/sqlutil"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// BuildConnectionString builds a postgres connection string from credentials or parameters
func BuildConnectionString(execCtx *model.ExecutionContext, node *model.Node, currentItem model.Item, allItems []model.Item) (string, error) {
	// 1. Check if direct connectionString is provided in parameters
	rawConnStr, _ := node.Parameters["connectionString"].(string)
	if rawConnStr != "" {
		evalConnStr, err := expr.EvaluateString(rawConnStr, currentItem, allItems, execCtx)
		if err == nil && strings.TrimSpace(evalConnStr) != "" {
			return strings.TrimSpace(evalConnStr), nil
		}
	}

	// 2. Read from credentials if present
	var credData map[string]interface{}
	if node.Credentials != nil {
		if credID, ok := node.Credentials["postgresAuth"]; ok && credID != "" && execCtx != nil {
			credData = execCtx.GetCredential(credID)
		}
	}

	getVal := func(key, def string) string {
		if credData != nil {
			if v, ok := credData[key]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); strings.TrimSpace(s) != "" {
					return strings.TrimSpace(s)
				}
			}
		}
		if v, ok := node.Parameters[key]; ok && v != nil {
			if s := fmt.Sprintf("%v", v); strings.TrimSpace(s) != "" {
				eval, err := expr.EvaluateString(s, currentItem, allItems, execCtx)
				if err == nil && strings.TrimSpace(eval) != "" {
					return strings.TrimSpace(eval)
				}
				return strings.TrimSpace(s)
			}
		}
		return def
	}

	// If credential itself contains a full connectionString
	if credData != nil {
		if cs, ok := credData["connectionString"].(string); ok && strings.TrimSpace(cs) != "" {
			return strings.TrimSpace(cs), nil
		}
	}

	host := getVal("host", "localhost")
	port := getVal("port", "5432")
	database := getVal("database", "postgres")
	user := getVal("user", "postgres")
	password := getVal("password", "")
	sslMode := getVal("sslMode", "disable")

	u := &url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(host, port),
		Path:   "/" + strings.TrimPrefix(database, "/"),
	}
	if user != "" && password != "" {
		u.User = url.UserPassword(user, password)
	} else if user != "" {
		u.User = url.User(user)
	}

	q := u.Query()
	if sslMode != "" {
		q.Set("sslmode", sslMode)
	}
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// Execute connects to PostgreSQL and runs the query
func (n *PostgresNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	connStr, err := BuildConnectionString(execCtx, node, currentItem, inputItems)
	if err != nil {
		return nil, fmt.Errorf("failed to build postgres connection string: %w", err)
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize postgres driver: %w", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	return sqlutil.Run(ctx, execCtx, node, inputItems, db)
}
