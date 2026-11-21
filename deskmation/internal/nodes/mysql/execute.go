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
	"github.com/go-sql-driver/mysql"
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

	if credData != nil {
		if cs, ok := credData["connectionString"].(string); ok && strings.TrimSpace(cs) != "" {
			return strings.TrimSpace(cs), nil
		}
	}

	host := sqlutil.ResolveParamOrCred("host", "localhost", credData, node, currentItem, allItems, execCtx)
	port := sqlutil.ResolveParamOrCred("port", "3306", credData, node, currentItem, allItems, execCtx)
	database := sqlutil.ResolveParamOrCred("database", "", credData, node, currentItem, allItems, execCtx)
	user := sqlutil.ResolveParamOrCred("user", "root", credData, node, currentItem, allItems, execCtx)
	password := sqlutil.ResolveParamOrCred("password", "", credData, node, currentItem, allItems, execCtx)

	tlsMode := sqlutil.ResolveParamOrCred("tlsMode", "false", credData, node, currentItem, allItems, execCtx)
	if tlsMode != "false" && tlsMode != "true" && tlsMode != "preferred" {
		return "", fmt.Errorf("Select a supported MySQL TLS mode")
	}
	config := mysql.NewConfig()
	config.User, config.Passwd, config.Net, config.Addr, config.DBName, config.ParseTime = user, password, "tcp", net.JoinHostPort(host, port), database, true
	if tlsMode != "false" {
		config.TLSConfig = tlsMode
	}
	dsn := config.FormatDSN()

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
