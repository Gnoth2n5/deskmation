package storage

import (
	"database/sql"
	"deskmation/internal/model"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

func (s *Storage) initDataTables() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS data_tables(id TEXT PRIMARY KEY,name TEXT NOT NULL,columns_json TEXT NOT NULL);CREATE TABLE IF NOT EXISTS data_rows(id TEXT PRIMARY KEY,table_id TEXT NOT NULL,values_json TEXT NOT NULL);CREATE INDEX IF NOT EXISTS data_rows_table_idx ON data_rows(table_id);CREATE TABLE IF NOT EXISTS workflow_state(workflow_id TEXT PRIMARY KEY,data_json TEXT NOT NULL,version INTEGER NOT NULL);`)
	return err
}

func (s *Storage) SaveDataTable(table model.DataTable) (model.DataTable, error) {
	if strings.TrimSpace(table.Name) == "" || len(table.Columns) == 0 || len(table.Columns) > 100 {
		return table, fmt.Errorf("Enter a table name and from 1 to 100 columns")
	}
	names := map[string]bool{}
	for _, c := range table.Columns {
		if c.Name == "" || c.Name == "id" || names[c.Name] {
			return table, fmt.Errorf("Use unique column names other than id")
		}
		names[c.Name] = true
		switch c.Type {
		case "string", "number", "boolean", "json":
		default:
			return table, fmt.Errorf("Select a supported column type")
		}
	}
	if table.ID == "" {
		table.ID = fmt.Sprintf("table_%d", time.Now().UnixNano())
	}
	data, err := json.Marshal(table.Columns)
	if err != nil {
		return table, err
	}
	var old string
	err = s.db.QueryRow("SELECT columns_json FROM data_tables WHERE id=?", table.ID).Scan(&old)
	if err != nil && err != sql.ErrNoRows {
		return table, err
	}
	if err == nil && old != string(data) {
		return table, fmt.Errorf("Create a new table to change its columns")
	}
	_, err = s.db.Exec("INSERT INTO data_tables VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name", table.ID, table.Name, string(data))
	return table, err
}
func (s *Storage) ListDataTables() ([]model.DataTable, error) {
	rows, err := s.db.Query("SELECT id,name,columns_json FROM data_tables ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.DataTable{}
	for rows.Next() {
		var t model.DataTable
		var raw string
		if err := rows.Scan(&t.ID, &t.Name, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &t.Columns); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Storage) DeleteDataTable(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM data_rows WHERE table_id=?", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM data_tables WHERE id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Storage) RunDataTable(request model.DataTableRequest) ([]model.DataRow, error) {
	if request.Operation == "get" || request.Operation == "delete" {
		request.Values = nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if request.RowID != "" {
		var owner string
		err := tx.QueryRow("SELECT table_id FROM data_rows WHERE id=?", request.RowID).Scan(&owner)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		if err == nil && owner != request.TableID {
			return nil, fmt.Errorf("The row belongs to another table")
		}
	}
	var raw string
	if err := tx.QueryRow("SELECT columns_json FROM data_tables WHERE id=?", request.TableID).Scan(&raw); err != nil {
		return nil, fmt.Errorf("Select an existing data table")
	}
	var columns []model.DataColumn
	if err := json.Unmarshal([]byte(raw), &columns); err != nil {
		return nil, err
	}
	valid := map[string]string{}
	for _, c := range columns {
		valid[c.Name] = c.Type
	}
	for _, validationValues := range []map[string]interface{}{request.Values, request.Filter} {
		for name, value := range validationValues {
			if name == "id" {
				if _, ok := value.(string); !ok {
					return nil, fmt.Errorf("Row IDs must contain a string")
				}
				if _, inValues := request.Values["id"]; inValues {
					return nil, fmt.Errorf("Set the row ID separately from values")
				}
				continue
			}
			kind, ok := valid[name]
			if !ok {
				return nil, fmt.Errorf("Column %q does not exist", name)
			}
			if value == nil {
				continue
			}
			good := false
			switch kind {
			case "string":
				_, good = value.(string)
			case "boolean":
				_, good = value.(bool)
			case "number":
				switch n := value.(type) {
				case float64:
					good = !math.IsNaN(n) && !math.IsInf(n, 0)
				case int, int64:
					good = true
				}
			case "json":
				_, e := json.Marshal(value)
				good = e == nil
			}
			if !good {
				return nil, fmt.Errorf("Column %q requires %s data", name, kind)
			}
		}
	}
	for name := range request.Filter {
		if name != "id" && valid[name] == "" {
			return nil, fmt.Errorf("Filter column %q does not exist", name)
		}
	}
	rows, err := tx.Query("SELECT id,values_json FROM data_rows WHERE table_id=? ORDER BY id", request.TableID)
	if err != nil {
		return nil, err
	}
	matches := []model.DataRow{}
	for rows.Next() {
		var row model.DataRow
		var raw string
		if err := rows.Scan(&row.ID, &raw); err != nil {
			rows.Close()
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &row.Values); err != nil {
			rows.Close()
			return nil, err
		}
		match := request.RowID == "" || request.RowID == row.ID
		for key, value := range request.Filter {
			actual := row.Values[key]
			if key == "id" {
				actual = row.ID
			}
			a, _ := json.Marshal(actual)
			b, _ := json.Marshal(value)
			match = match && string(a) == string(b)
		}
		if match {
			matches = append(matches, row)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	switch request.Operation {
	case "get":
		if request.Limit <= 0 {
			request.Limit = 100
		}
		if request.Limit > 10000 {
			return nil, fmt.Errorf("Use a row limit from 1 to 10,000")
		}
		if len(matches) > request.Limit {
			matches = matches[:request.Limit]
		}
		return matches, nil
	case "delete":
		if request.RowID == "" && len(request.Filter) == 0 {
			return nil, fmt.Errorf("Set a row ID or filter before deleting rows")
		}
		for _, row := range matches {
			if _, err := tx.Exec("DELETE FROM data_rows WHERE id=?", row.ID); err != nil {
				return nil, err
			}
		}
	case "update", "upsert", "insert":
		if request.Operation == "insert" || request.Operation == "upsert" && len(matches) == 0 {
			if request.Operation == "upsert" && request.RowID == "" && len(request.Filter) == 0 {
				return nil, fmt.Errorf("Set a row ID or filter for upsert")
			}
			id := request.RowID
			if id == "" {
				if value, ok := request.Filter["id"].(string); ok {
					id = value
				}
			}
			if id == "" {
				id = fmt.Sprintf("row_%d", time.Now().UnixNano())
			}
			matches = []model.DataRow{{ID: id, Values: map[string]interface{}{}}}
			for k, v := range request.Filter {
				if k != "id" {
					matches[0].Values[k] = v
				}
			}
		} else if request.RowID == "" && len(request.Filter) == 0 {
			return nil, fmt.Errorf("Set a row ID or filter before updating rows")
		}
		for i := range matches {
			for k, v := range request.Values {
				matches[i].Values[k] = v
			}
			data, err := json.Marshal(matches[i].Values)
			if err != nil {
				return nil, err
			}
			if request.Operation == "insert" {
				_, err = tx.Exec("INSERT INTO data_rows VALUES(?,?,?)", matches[i].ID, request.TableID, string(data))
			} else {
				_, err = tx.Exec("INSERT INTO data_rows VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET values_json=excluded.values_json WHERE table_id=excluded.table_id", matches[i].ID, request.TableID, string(data))
			}
			if err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("Select a supported table operation")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return matches, nil
}

func (s *Storage) LoadWorkflowState(id string) (map[string]interface{}, int64, error) {
	var raw string
	var version int64
	err := s.db.QueryRow("SELECT data_json,version FROM workflow_state WHERE workflow_id=?", id).Scan(&raw, &version)
	if err == sql.ErrNoRows {
		return map[string]interface{}{}, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	state := map[string]interface{}{}
	err = json.Unmarshal([]byte(raw), &state)
	return state, version, err
}
func (s *Storage) SaveWorkflowState(id string, state map[string]interface{}, version int64) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if len(data) > 4<<20 {
		return fmt.Errorf("Workflow state exceeds 4 MiB")
	}
	if version == 0 {
		_, err = s.db.Exec("INSERT INTO workflow_state VALUES(?,?,1)", id, string(data))
		return err
	}
	result, err := s.db.Exec("UPDATE workflow_state SET data_json=?,version=version+1 WHERE workflow_id=? AND version=?", string(data), id, version)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return fmt.Errorf("Workflow state changed in another execution. Run this workflow again")
	}
	return err
}
