package merge

import (
	"context"
	"database/sql"
	"deskmation/internal/model"
	"encoding/json"
	"fmt"
	_ "modernc.org/sqlite"
	"sort"
	"strings"
)

func queryInputs(ctx context.Context, execution *model.ExecutionContext, current *model.Node, count int) ([][]model.Item, error) {
	query, _ := current.Parameters["query"].(string)
	upper := strings.ToUpper(strings.TrimSpace(query))
	words := strings.Fields(upper)
	if len(words) == 0 || words[0] != "SELECT" && words[0] != "WITH" {
		return nil, fmt.Errorf("Use a SELECT query on the Merge inputs")
	}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	all := []model.Item{}
	for input := 0; input < count; input++ {
		items := execution.GetNodeInput(current.ID, input)
		all = append(all, items...)
		keys := map[string]bool{}
		for _, item := range items {
			for key := range item.JSON {
				keys[key] = true
			}
		}
		columns := []string{}
		for key := range keys {
			if key == "__item_index" {
				return nil, fmt.Errorf("Rename the reserved __item_index field before Merge")
			}
			columns = append(columns, key)
		}
		sort.Strings(columns)
		quote := func(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }
		defs := []string{`"__item_index" INTEGER`}
		for _, key := range columns {
			defs = append(defs, quote(key))
		}
		table := fmt.Sprintf("input%d", input+1)
		if _, err := db.ExecContext(ctx, "CREATE TABLE "+table+" ("+strings.Join(defs, ",")+")"); err != nil {
			return nil, err
		}
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(columns)+1), ",")
		for index, item := range items {
			values := []interface{}{index}
			for _, key := range columns {
				v := item.JSON[key]
				switch v.(type) {
				case map[string]interface{}, []interface{}:
					raw, err := json.Marshal(v)
					if err != nil {
						return nil, err
					}
					v = string(raw)
				}
				values = append(values, v)
			}
			if _, err := db.ExecContext(ctx, "INSERT INTO "+table+" VALUES ("+placeholders+")", values...); err != nil {
				return nil, err
			}
		}
	}
	if _, err := db.ExecContext(ctx, "PRAGMA query_only=ON"); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	output := []model.Item{}
	links := model.PairAll(all)
	for rows.Next() {
		values := make([]interface{}, len(columns))
		targets := make([]interface{}, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		for i, key := range columns {
			data[key] = values[i]
		}
		output = append(output, model.Item{JSON: data, PairedItem: links})
		if len(output) > 100000 {
			return nil, fmt.Errorf("Merge SQL output exceeds 100,000 items")
		}
	}
	return [][]model.Item{output}, rows.Err()
}
