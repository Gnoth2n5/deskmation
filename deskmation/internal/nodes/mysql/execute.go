package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/nodes/sqlutil"
	_ "github.com/go-sql-driver/mysql"
)

// BuildDSN builds a MySQL DSN from credentials or parameters
func BuildDSN(execCtx *model.ExecutionContext, node *model.Node, currentItem model.Item, allItems []model.Item) (string, error) {
	// 1. Direct connectionString / DSN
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
		if credID, ok := node.Credentials["mysqlAuth"]; ok && credID != "" && execCtx != nil {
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

	if credData != nil {
		if cs, ok := credData["connectionString"].(string); ok && strings.TrimSpace(cs) != "" {
			return strings.TrimSpace(cs), nil
		}
	}

	host := getVal("host", "localhost")
	port := getVal("port", "3306")
	database := getVal("database", "")
	user := getVal("user", "root")
	password := getVal("password", "")

	var auth string
	if user != "" && password != "" {
		auth = fmt.Sprintf("%s:%s@", user, password)
	} else if user != "" {
		auth = fmt.Sprintf("%s@", user)
	}

	addr := net.JoinHostPort(host, port)
	dsn := fmt.Sprintf("%stcp(%s)/%s?parseTime=true", auth, addr, database)
	return dsn, nil
}

// Execute connects to MySQL and runs the query
func (n *MySQLNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	dsn, err := BuildDSN(execCtx, node, currentItem, inputItems)
	if err != nil {
		return nil, fmt.Errorf("failed to build mysql dsn: %w", err)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize mysql driver: %w", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to mysql: %w", err)
	}

	return sqlutil.Run(ctx, execCtx, node, inputItems, db)
}

