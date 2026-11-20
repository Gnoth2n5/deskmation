package model

func CredentialTypes() []CredentialTypeDescriptor {
	return []CredentialTypeDescriptor{
		{Type: "httpBearerAuth", DisplayName: "Bearer token", Properties: []PropertyDefinition{{Name: "token", DisplayName: "Token", Type: "password", Required: true}}},
		{Type: "httpHeaderAuth", DisplayName: "Header authentication", Properties: []PropertyDefinition{{Name: "name", DisplayName: "Header name", Type: "string", Default: "X-API-KEY", Required: true}, {Name: "value", DisplayName: "Header value", Type: "password", Required: true}}},
		{Type: "httpBasicAuth", DisplayName: "Basic authentication", Properties: []PropertyDefinition{{Name: "user", DisplayName: "Username", Type: "string", Required: true}, {Name: "password", DisplayName: "Password", Type: "password", Required: true}}},
		{Type: "postgresAuth", DisplayName: "PostgreSQL", Properties: []PropertyDefinition{{Name: "host", DisplayName: "Host", Type: "string", Default: "localhost", Required: true}, {Name: "port", DisplayName: "Port", Type: "number", Default: 5432}, {Name: "database", DisplayName: "Database", Type: "string", Required: true}, {Name: "user", DisplayName: "User", Type: "string", Required: true}, {Name: "password", DisplayName: "Password", Type: "password"}, {Name: "sslMode", DisplayName: "SSL mode", Type: "options", Default: "require", Options: []PropertyOption{{Name: "Require", Value: "require"}, {Name: "Verify full", Value: "verify-full"}, {Name: "Disable", Value: "disable"}}}}},
		{Type: "mysqlAuth", DisplayName: "MySQL", Properties: []PropertyDefinition{{Name: "host", DisplayName: "Host", Type: "string", Default: "localhost", Required: true}, {Name: "port", DisplayName: "Port", Type: "number", Default: 3306}, {Name: "database", DisplayName: "Database", Type: "string", Required: true}, {Name: "user", DisplayName: "User", Type: "string", Required: true}, {Name: "password", DisplayName: "Password", Type: "password"}, {Name: "tlsMode", DisplayName: "TLS mode", Type: "options", Default: "false", Options: []PropertyOption{{Name: "Disabled", Value: "false"}, {Name: "Require verified TLS", Value: "true"}, {Name: "Use TLS when available", Value: "preferred"}}}}},
		{Type: "smtp", DisplayName: "SMTP", Properties: []PropertyDefinition{{Name: "host", DisplayName: "Host", Type: "string", Required: true}, {Name: "port", DisplayName: "Port", Type: "number", Default: 587}, {Name: "user", DisplayName: "Username", Type: "string"}, {Name: "password", DisplayName: "Password", Type: "password"}, {Name: "secure", DisplayName: "Use implicit TLS", Type: "boolean", Default: false}}},
		{Type: "telegramApi", DisplayName: "Telegram bot", Properties: []PropertyDefinition{{Name: "botToken", DisplayName: "Bot token", Type: "password", Required: true}}},
		{Type: "discordWebhook", DisplayName: "Discord webhook", Properties: []PropertyDefinition{{Name: "webhookUrl", DisplayName: "Webhook URL", Type: "password", Required: true}}},
		{Type: "slackWebhook", DisplayName: "Slack webhook", Properties: []PropertyDefinition{{Name: "webhookUrl", DisplayName: "Webhook URL", Type: "password", Required: true}}},
		{Type: "imap", DisplayName: "IMAP email", Properties: []PropertyDefinition{
			{Name: "host", DisplayName: "Host", Type: "string", Required: true},
			{Name: "port", DisplayName: "Port", Type: "number", Default: 993},
			{Name: "user", DisplayName: "Username", Type: "string", Required: true},
			{Name: "password", DisplayName: "Password or app password", Type: "password", Required: true},
			{Name: "tlsMode", DisplayName: "Connection security", Type: "options", Default: "tls", Options: []PropertyOption{{Name: "TLS", Value: "tls"}, {Name: "STARTTLS", Value: "starttls"}, {Name: "Unencrypted local server", Value: "none"}}},
		}},
	}
}
