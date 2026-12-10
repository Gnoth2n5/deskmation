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
	mode, _ := node.Parameters["connectionMode"].(string)
	if mode != "" && mode != "credential" && mode != "url" && mode != "fields" {
		return "", fmt.Errorf("Connection source is invalid. Select a connection source.")
	}
	// 1. Direct connectionString / DSN
	rawConnStr, _ := node.Parameters["connectionString"].(string)
	if rawConnStr != "" && (mode == "" || mode == "url") {
		evalConnStr, err := expr.EvaluateString(rawConnStr, currentItem, allItems, execCtx)
		if err == nil && strings.TrimSpace(evalConnStr) != "" {
			return strings.TrimSpace(evalConnStr), nil
		}
	}
	if mode == "url" {
		return "", fmt.Errorf("Connection string is empty or invalid. Check the connection string.")
	}

	// 2. Read from credentials if present
	var credData map[string]interface{}
	if node.Credentials != nil && (mode == "" || mode == "credential") {
		if credID, ok := node.Credentials["mysqlAuth"]; ok && credID != "" && execCtx != nil {
			credData = execCtx.GetCredential(credID)
		}
	}
	if mode == "credential" && credData == nil {
		return "", fmt.Errorf("A MySQL credential is required. Select a saved credential.")
	}

	if credData != nil {
		if cs, ok := credData["connectionString"].(string); ok && strings.TrimSpace(cs) != "" {
			return strings.TrimSpace(cs), nil
		}
	}

	connectionNode := *node
	if mode == "credential" {
		connectionNode.Parameters = map[string]interface{}{}
	}
	host := sqlutil.ResolveParamOrCred("host", "localhost", credData, &connectionNode, currentItem, allItems, execCtx)
	port := sqlutil.ResolveParamOrCred("port", "3306", credData, &connectionNode, currentItem, allItems, execCtx)
	database := sqlutil.ResolveParamOrCred("database", "", credData, &connectionNode, currentItem, allItems, execCtx)
	user := sqlutil.ResolveParamOrCred("user", "root", credData, &connectionNode, currentItem, allItems, execCtx)
	password := sqlutil.ResolveParamOrCred("password", "", credData, &connectionNode, currentItem, allItems, execCtx)

	tlsMode := sqlutil.ResolveParamOrCred("tlsMode", "false", credData, &connectionNode, currentItem, allItems, execCtx)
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
