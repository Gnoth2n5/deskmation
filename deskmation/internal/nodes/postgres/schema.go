package postgres

import (
	"deskmation/internal/model"
	"deskmation/internal/nodes/sqlutil"
)

// Properties định nghĩa tham số cho node PostgreSQL
var Properties = []model.PropertyDefinition{
	{
		Name:        "connectionString",
		DisplayName: "Connection URL (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "postgres://user:password@localhost:5432/mydb?sslmode=disable",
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
		Default:     5432,
		Placeholder: "5432",
		Description: "Service port",
	},
	{
		Name:        "database",
		DisplayName: "Database",
		Type:        "string",
		Default:     "postgres",
		Placeholder: "postgres",
		Description: "Database name",
	},
	{
		Name:        "user",
		DisplayName: "User",
		Type:        "string",
		Default:     "postgres",
		Placeholder: "postgres",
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
		Name:        "sslMode",
		DisplayName: "SSL Mode",
		Type:        "options",
		Default:     "disable",
		Description: "SSL connection mode",
		Options: []model.PropertyOption{
			{Name: "Disable", Value: "disable"},
			{Name: "Require", Value: "require"},
			{Name: "Verify CA", Value: "verify-ca"},
			{Name: "Verify Full", Value: "verify-full"},
		},
	},
	{
		Name:        "query",
		DisplayName: "SQL Query",
		Type:        "string",
		Default:     "SELECT 1;",
		Placeholder: "SELECT * FROM users WHERE active = true;",
		Description: "SQL statement to execute",
		Required:    true,
	},
}

func init() { Properties = sqlutil.Properties(Properties) }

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
