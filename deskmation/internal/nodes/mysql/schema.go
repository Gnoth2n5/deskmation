package mysql

import (
	"deskmation/internal/model"
	"deskmation/internal/nodes/sqlutil"
)

// Properties định nghĩa tham số cho node MySQL
var Properties = []model.PropertyDefinition{
	{
		Name:        "connectionString",
		DisplayName: "DSN / Connection String (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "root:secret@tcp(localhost:3306)/mydb?parseTime=true",
		Description: "Connection URL or DSN. Leave empty to use a saved credential or the fields below.",
	},
	{
		Name:        "host",
		DisplayName: "Host",
		Type:        "string",
		Default:     "localhost",
		Placeholder: "localhost",
		Description: "Database or SMTP host",
	},
	{
		Name:        "port",
		DisplayName: "Port",
		Type:        "number",
		Default:     3306,
		Placeholder: "3306",
		Description: "Service port",
	},
	{
		Name:        "database",
		DisplayName: "Database",
		Type:        "string",
		Default:     "",
		Placeholder: "my_database",
		Description: "Database name",
	},
	{
		Name:        "user",
		DisplayName: "User",
		Type:        "string",
		Default:     "root",
		Placeholder: "root",
		Description: "Account username",
	},
	{
		Name:        "password",
		DisplayName: "Password",
		Type:        "password",
		Default:     "",
		Placeholder: "••••••••",
		Description: "Account password. A saved credential is recommended.",
	},
	{
		Name:        "query",
		DisplayName: "SQL Query",
		Type:        "string",
		Default:     "SELECT 1;",
		Placeholder: "SELECT * FROM orders WHERE status = 'pending';",
		Description: "SQL statement to execute",
		Required:    true,
	},
}

func init() { Properties = sqlutil.Properties(Properties) }

func init() {
	Properties = append(Properties, model.PropertyDefinition{Name: "tlsMode", DisplayName: "TLS mode", Type: "options", Default: "false", Options: []model.PropertyOption{{Name: "Disabled", Value: "false"}, {Name: "Require verified TLS", Value: "true"}, {Name: "Use TLS when available", Value: "preferred"}}})
}

func init() {
	for i := range Properties {
		field := &Properties[i]
		switch field.Name {
		case "connectionString":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"connectionMode": {nil, "", "url"}}}
		case "host", "port", "database", "user", "password", "sslMode", "tlsMode":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"connectionMode": {nil, "", "fields"}}}
		}
	}
}
