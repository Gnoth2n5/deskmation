package sqlutil

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
)

type queryExecutor interface {
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
}

var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func quoteIdentifier(value, dialect string) (string, error) {
	parts := strings.Split(value, ".")
	quote := `"`
	if dialect == "deskmation.mysql" {
		quote = "`"
	}
	for i, part := range parts {
		if !identifierPattern.MatchString(part) {
			return "", fmt.Errorf("Table or column name %q is not valid", value)
		}
		parts[i] = quote + part + quote
	}
	return strings.Join(parts, "."), nil
}

func resolveJSON(value interface{}, item model.Item, all []model.Item, ctx *model.ExecutionContext) (interface{}, error) {
	if text, ok := value.(string); ok {
		if strings.HasPrefix(strings.TrimSpace(text), "{{") {
			return expr.EvaluateValue(text, item, all, ctx)
		}
		if text == "" {
			return nil, nil
		}
		if err := json.Unmarshal([]byte(text), &value); err != nil {
			return nil, fmt.Errorf("Query data must contain valid JSON: %w", err)
		}
	}
	return expr.EvaluateValue(value, item, all, ctx)
}

func buildQuery(current *model.Node, item model.Item, all []model.Item, ctx *model.ExecutionContext) (string, []interface{}, error) {
	operation, _ := current.Parameters["operation"].(string)
	if operation == "" || operation == "executeQuery" {
		query, _ := current.Parameters["query"].(string)
		if strings.TrimSpace(query) == "" {
			return "", nil, fmt.Errorf("SQL query is required")
		}
		query, err := expr.EvaluateString(query, item, all, ctx)
		if err != nil {
			return "", nil, err
		}
		raw, err := resolveJSON(current.Parameters["queryParameters"], item, all, ctx)
		if err != nil {
			return "", nil, err
		}
		if raw == nil {
			return query, nil, nil
		}
		arguments, ok := raw.([]interface{})
		if !ok {
			return "", nil, fmt.Errorf("Query parameters must be an array")
		}
		return query, arguments, nil
	}
	tableName, _ := current.Parameters["table"].(string)
	table, err := quoteIdentifier(tableName, current.Type)
	if err != nil {
		return "", nil, err
	}
	arguments := []interface{}{}
	bind := func(value interface{}) string {
		if _, ok := value.(map[string]interface{}); ok {
			data, _ := json.Marshal(value)
			value = string(data)
		}
		if _, ok := value.([]interface{}); ok {
			data, _ := json.Marshal(value)
			value = string(data)
		}
		arguments = append(arguments, value)
		if current.Type == "deskmation.postgres" {
			return fmt.Sprintf("$%d", len(arguments))
		}
		return "?"
	}
	rawData, err := resolveJSON(current.Parameters["data"], item, all, ctx)
	if err != nil {
		return "", nil, err
	}
	data, ok := rawData.(map[string]interface{})
	if rawData == nil {
		data = item.JSON
	} else if !ok {
		return "", nil, fmt.Errorf("Row data must be an object")
	}
	rawWhere, err := resolveJSON(current.Parameters["where"], item, all, ctx)
	if err != nil {
		return "", nil, err
	}
	where, ok := rawWhere.(map[string]interface{})
	if rawWhere != nil && !ok {
		return "", nil, fmt.Errorf("Where filters must be an object")
	}
	keys := func(values map[string]interface{}) []string {
		names := []string{}
		for key := range values {
			names = append(names, key)
		}
		sort.Strings(names)
		return names
	}
	quoted := func(names []string) ([]string, error) {
		result := []string{}
		for _, name := range names {
			column, err := quoteIdentifier(strings.TrimSpace(name), current.Type)
			if err != nil {
				return nil, err
			}
			result = append(result, column)
		}
		return result, nil
	}
	whereSQL := func() (string, error) {
		terms := []string{}
		for _, key := range keys(where) {
			column, err := quoteIdentifier(key, current.Type)
			if err != nil {
				return "", err
			}
			if where[key] == nil {
				terms = append(terms, column+" IS NULL")
			} else {
				terms = append(terms, column+" = "+bind(where[key]))
			}
		}
		if len(terms) == 0 {
			return "", nil
		}
		return " WHERE " + strings.Join(terms, " AND "), nil
	}
	switch operation {
	case "select":
		columns, _ := current.Parameters["columns"].(string)
		if columns == "" {
			columns = "*"
		}
		if columns != "*" {
			names, err := quoted(strings.Split(columns, ","))
			if err != nil {
				return "", nil, err
			}
			columns = strings.Join(names, ", ")
		}
		condition, err := whereSQL()
		if err != nil {
			return "", nil, err
		}
		limit := node.ToInt(current.Parameters["limit"], 100)
		if limit < 1 || limit > 10000 {
			return "", nil, fmt.Errorf("Select limit must be between 1 and 10000")
		}
		return "SELECT " + columns + " FROM " + table + condition + " LIMIT " + bind(limit), arguments, nil
	case "insert", "upsert":
		names := keys(data)
		if len(names) == 0 {
			return "", nil, fmt.Errorf("Provide row data before inserting")
		}
		columns, err := quoted(names)
		if err != nil {
			return "", nil, err
		}
		placeholders := []string{}
		for _, key := range names {
			placeholders = append(placeholders, bind(data[key]))
		}
		query := "INSERT INTO " + table + " (" + strings.Join(columns, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
		if operation == "upsert" {
			conflict, _ := current.Parameters["conflictColumns"].(string)
			if conflict == "" {
				conflict = "id"
			}
			conflictNames := strings.Split(conflict, ",")
			conflictSQL, err := quoted(conflictNames)
			if err != nil {
				return "", nil, err
			}
			assignments := []string{}
			for i, key := range names {
				if current.Type == "deskmation.mysql" {
					assignments = append(assignments, columns[i]+" = "+bind(data[key]))
				} else {
					assignments = append(assignments, columns[i]+" = excluded."+columns[i])
				}
			}
			if current.Type == "deskmation.mysql" {
				query += " ON DUPLICATE KEY UPDATE " + strings.Join(assignments, ", ")
			} else {
				query += " ON CONFLICT (" + strings.Join(conflictSQL, ", ") + ") DO UPDATE SET " + strings.Join(assignments, ", ")
			}
		}
		return query, arguments, nil
	case "update", "delete":
		if len(where) == 0 {
			return "", nil, fmt.Errorf("Add a where filter before updating or deleting rows")
		}
		query := "DELETE FROM " + table
		if operation == "update" {
			terms := []string{}
			for _, key := range keys(data) {
				column, err := quoteIdentifier(key, current.Type)
				if err != nil {
					return "", nil, err
				}
				terms = append(terms, column+" = "+bind(data[key]))
			}
			if len(terms) == 0 {
				return "", nil, fmt.Errorf("Provide fields to update")
			}
			query = "UPDATE " + table + " SET " + strings.Join(terms, ", ")
		}
		condition, err := whereSQL()
		return query + condition, arguments, err
	default:
		return "", nil, fmt.Errorf("Database operation %q is not supported", operation)
	}
}
