package sqlite

import (
	"deskmation/internal/model"
	"deskmation/internal/nodes/sqlutil"
)

// Properties defines configuration properties for SQLite node
var Properties = []model.PropertyDefinition{
	{
		Name:        "databasePath",
		DisplayName: "Database File Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/database.db",
		Description: "Path to the local SQLite database",
		Required:    true,
	},
	{
		Name:        "query",
		DisplayName: "SQL Query",
		Type:        "string",
		Default:     "SELECT 1;",
		Placeholder: "SELECT * FROM users WHERE active = 1;",
		Description: "SQL statement to execute",
		Required:    true,
	},
}

func init() { Properties = sqlutil.Properties(Properties) }

func init() {
	for i := range Properties {
		if Properties[i].Name == "databasePath" {
			Properties[i].DisplayOptions = &model.DisplayOptions{Hide: map[string][]interface{}{"connectionMode": {"credential"}}}
		}
	}
}
