package sqlutil

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// IsQuery checks if the SQL statement is expected to return rows
func IsQuery(query string) bool {
	clean := strings.TrimSpace(query)
	// Strip leading SQL comments if present
	for strings.HasPrefix(clean, "--") || strings.HasPrefix(clean, "/*") {
		if strings.HasPrefix(clean, "--") {
			if idx := strings.Index(clean, "\n"); idx != -1 {
				clean = strings.TrimSpace(clean[idx+1:])
			} else {
				return false
			}
		} else if strings.HasPrefix(clean, "/*") {
			if idx := strings.Index(clean, "*/"); idx != -1 {
				clean = strings.TrimSpace(clean[idx+2:])
			} else {
				return false
			}
		}
	}

	upper := strings.ToUpper(clean)
	prefixes := []string{"SELECT", "PRAGMA", "SHOW", "EXPLAIN", "DESC", "DESCRIBE", "WITH"}
	for _, p := range prefixes {
		if strings.HasPrefix(upper, p) {
			return true
		}
	}
	return strings.Contains(upper, "RETURNING")
}

// ExecuteQueryOrExec executes a SQL statement against db, returning items
func ExecuteQueryOrExec(ctx context.Context, db queryExecutor, query string, arguments ...interface{}) ([]model.Item, error) {
	if IsQuery(query) {
		rows, err := db.QueryContext(ctx, query, arguments...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		var items []model.Item
		for rows.Next() {
			vals := make([]interface{}, len(cols))
			ptrs := make([]interface{}, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return nil, err
			}

			row := make(map[string]interface{}, len(cols))
			for i, col := range cols {
				v := vals[i]
				switch val := v.(type) {
				case []byte:
					row[col] = string(val)
				case time.Time:
					row[col] = val.Format(time.RFC3339)
				default:
					row[col] = val
				}
			}
			items = append(items, model.Item{JSON: row})
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if items == nil {
			items = []model.Item{}
		}
		return items, nil
	}

	res, err := db.ExecContext(ctx, query, arguments...)
	if err != nil {
		return nil, err
	}

	rowsAffected, _ := res.RowsAffected()
	lastInsertId, _ := res.LastInsertId()

	return []model.Item{
		{
			JSON: map[string]interface{}{
				"rowsAffected": rowsAffected,
				"lastInsertId": lastInsertId,
				"success":      true,
			},
		},
	}, nil
}

// Run executes SQL query for each input item, evaluating expressions
func Run(ctx context.Context, execCtx *model.ExecutionContext, current *model.Node, inputItems []model.Item, db *sql.DB) ([][]model.Item, error) {
	items := inputItems
	if len(items) == 0 {
		items = []model.Item{{JSON: map[string]interface{}{}}}
	}
	mode, _ := current.Parameters["queryBatching"].(string)
	if mode == "single" {
		items = items[:1]
	}
	var executor queryExecutor = db
	var transaction *sql.Tx
	if mode == "transaction" {
		var err error
		transaction, err = db.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		defer transaction.Rollback()
		executor = transaction
	}
	output := []model.Item{}
	for _, item := range items {
		query, arguments, err := buildQuery(current, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
		rows, err := ExecuteQueryOrExec(ctx, executor, query, arguments...)
		if err != nil {
			return nil, err
		}
		if format, _ := current.Parameters["largeNumbersOutput"].(string); format == "text" {
			for _, row := range rows {
				for key, value := range row.JSON {
					if number, ok := value.(int64); ok {
						row.JSON[key] = fmt.Sprint(number)
					}
				}
			}
		}
		for i := range rows {
			rows[i] = model.WithPair(rows[i], item)
		}
		output = append(output, rows...)
	}
	if transaction != nil {
		if err := transaction.Commit(); err != nil {
			return nil, err
		}
	}
	return [][]model.Item{output}, nil
}

// ResolveParamOrCred resolves a configuration value from credential data, node parameters, or default value
func ResolveParamOrCred(key, def string, credData map[string]interface{}, node *model.Node, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) string {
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
