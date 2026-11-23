package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/nodes/sqlutil"
	_ "modernc.org/sqlite"
)

// Execute thực hiện truy vấn SQL trên SQLite database
func (n *SQLiteNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	rawDBPath, _ := node.Parameters["databasePath"].(string)
	mode, _ := node.Parameters["connectionMode"].(string)
	dbPath := rawDBPath
	var err error
	if mode == "credential" || dbPath == "" && node.Credentials["sqliteConnection"] != "" {
		if execCtx == nil {
			return nil, fmt.Errorf("A SQLite connection is required. Select a saved connection.")
		}
		values := execCtx.GetCredential(node.Credentials["sqliteConnection"])
		dbPath, _ = values["databasePath"].(string)
	} else {
		dbPath, err = expr.EvaluateString(rawDBPath, currentItem, inputItems, execCtx)
		if err != nil {
			dbPath = rawDBPath
		}
	}
	dbPath = strings.TrimSpace(dbPath)
	if dbPath == "" {
		return nil, fmt.Errorf("databasePath is required for SQLite node")
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database at %s: %w", dbPath, err)
	}
	defer db.Close()

	return sqlutil.Run(ctx, execCtx, node, inputItems, db)
}
