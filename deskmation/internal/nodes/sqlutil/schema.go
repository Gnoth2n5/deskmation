package sqlutil

import "deskmation/internal/model"

func Properties(connection []model.PropertyDefinition) []model.PropertyDefinition {
	for i := range connection {
		if connection[i].Name == "query" {
			connection[i].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"executeQuery"}}}
		}
	}
	crud := map[string][]interface{}{"operation": {"select", "insert", "update", "upsert", "delete"}}
	result := []model.PropertyDefinition{{Name: "operation", DisplayName: "Operation", Type: "options", Default: "executeQuery", Options: []model.PropertyOption{{Name: "Execute query", Value: "executeQuery"}, {Name: "Select", Value: "select"}, {Name: "Insert", Value: "insert"}, {Name: "Update", Value: "update"}, {Name: "Insert or update", Value: "upsert"}, {Name: "Delete rows", Value: "delete"}}}}
	result = append(result, connection...)
	return append(result,
		model.PropertyDefinition{Name: "queryParameters", DisplayName: "Query parameters", Type: "json", Default: "[]", Description: "Values for placeholders, such as $1 for PostgreSQL or ? for SQLite and MySQL", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"executeQuery"}}}},
		model.PropertyDefinition{Name: "queryBatching", DisplayName: "Query batching", Type: "options", Default: "independent", Options: []model.PropertyOption{{Name: "Each item independently", Value: "independent"}, {Name: "First item only", Value: "single"}, {Name: "Transaction", Value: "transaction"}}},
		model.PropertyDefinition{Name: "table", DisplayName: "Table", Type: "string", Required: true, DisplayOptions: &model.DisplayOptions{Show: crud}},
		model.PropertyDefinition{Name: "data", DisplayName: "Row data", Type: "json", Default: "{{ $json }}", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"insert", "update", "upsert"}}}},
		model.PropertyDefinition{Name: "where", DisplayName: "Where filters", Type: "json", Default: "{}", Description: "Fields and values to match. Updates and deletes require at least one filter.", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"select", "update", "delete"}}}},
		model.PropertyDefinition{Name: "columns", DisplayName: "Columns", Type: "string", Default: "*", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"select"}}}},
		model.PropertyDefinition{Name: "limit", DisplayName: "Limit", Type: "number", Default: 100, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"select"}}}},
		model.PropertyDefinition{Name: "conflictColumns", DisplayName: "Conflict columns", Type: "string", Default: "id", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"upsert"}}}},
		model.PropertyDefinition{Name: "largeNumbersOutput", DisplayName: "Large number format", Type: "options", Default: "numbers", Options: []model.PropertyOption{{Name: "Numbers", Value: "numbers"}, {Name: "Text", Value: "text"}}},
	)
}
