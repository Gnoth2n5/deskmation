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
	mode, _ := node.Parameters["connectionMode"].(string)
	if mode != "" && mode != "credential" && mode != "url" && mode != "fields" {
		return "", fmt.Errorf("Connection source is invalid. Select a connection source.")
	}
	// 1. Check if direct connectionString is provided in parameters
	rawConnStr, _ := node.Parameters["connectionString"].(string)
	if rawConnStr != "" && (mode == "" || mode == "url") {
		evalConnStr, err := expr.EvaluateString(rawConnStr, currentItem, allItems, execCtx)
		if err == nil && strings.TrimSpace(evalConnStr) != "" {
			return strings.TrimSpace(evalConnStr), nil
		}
	}
	if mode == "url" {
		return "", fmt.Errorf("Connection URL is empty or invalid. Check the connection URL.")
	}

	// 2. Read from credentials if present
	var credData map[string]interface{}
	if node.Credentials != nil && (mode == "" || mode == "credential") {
		if credID, ok := node.Credentials["postgresAuth"]; ok && credID != "" && execCtx != nil {
			credData = execCtx.GetCredential(credID)
		}
	}
	if mode == "credential" && credData == nil {
		return "", fmt.Errorf("A PostgreSQL credential is required. Select a saved credential.")
	}

	// If credential itself contains a full connectionString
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
	port := sqlutil.ResolveParamOrCred("port", "5432", credData, &connectionNode, currentItem, allItems, execCtx)
	database := sqlutil.ResolveParamOrCred("database", "postgres", credData, &connectionNode, currentItem, allItems, execCtx)
	user := sqlutil.ResolveParamOrCred("user", "postgres", credData, &connectionNode, currentItem, allItems, execCtx)
	password := sqlutil.ResolveParamOrCred("password", "", credData, &connectionNode, currentItem, allItems, execCtx)
	sslMode := sqlutil.ResolveParamOrCred("sslMode", "disable", credData, &connectionNode, currentItem, allItems, execCtx)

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
