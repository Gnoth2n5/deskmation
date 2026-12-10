package emailsend

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Email Send qua SMTP
var Properties = []model.PropertyDefinition{
	{
		Name:        "host",
		DisplayName: "SMTP Host",
		Type:        "string",
		Default:     "smtp.gmail.com",
		Placeholder: "smtp.gmail.com",
		Description: "Database or SMTP host",
		Required:    true,
	},
	{
		Name:        "port",
		DisplayName: "Port",
		Type:        "number",
		Default:     587,
		Placeholder: "587",
		Description: "Service port",
	},
	{
		Name:        "user",
		DisplayName: "User / Email",
		Type:        "string",
		Default:     "",
		Placeholder: "user@example.com",
		Description: "Account username",
	},
	{
		Name:        "password",
		DisplayName: "Password",
		Type:        "string",
		Default:     "",
		Placeholder: "••••••••",
		Description: "Account password. A saved credential is recommended.",
	},
	{
		Name:        "secure",
		DisplayName: "SSL / TLS (Port 465)",
		Type:        "boolean",
		Default:     false,
		Description: "Use an implicit TLS connection, normally on port 465",
	},
	{
		Name:        "from",
		DisplayName: "From Email",
		Type:        "string",
		Default:     "",
		Placeholder: "sender@example.com",
		Description: "Sender email address. Leave empty to use the SMTP username.",
	},
	{
		Name:        "to",
		DisplayName: "To",
		Type:        "string",
		Default:     "",
		Placeholder: "recipient1@example.com, recipient2@example.com",
		Description: "Recipient email addresses, separated by commas",
		Required:    true,
	},
	{
		Name:        "cc",
		DisplayName: "CC (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "manager@example.com",
		Description: "CC email addresses, separated by commas",
	},
	{
		Name:        "subject",
		DisplayName: "Subject",
		Type:        "string",
		Default:     "",
		Placeholder: "Report from Deskmation",
		Description: "Email subject",
		Required:    true,
	},
	{
		Name:        "bodyType",
		DisplayName: "Body Format",
		Type:        "options",
		Default:     "html",
		Description: "Email content format",
		Options: []model.PropertyOption{
			{Name: "HTML", Value: "html"},
			{Name: "Plain Text", Value: "plain"},
		},
	},
	{
		Name:        "body",
		DisplayName: "Message Body",
		Type:        "string",
		Default:     "",
		Placeholder: "<h1>Daily report</h1><p>Tasks completed</p>",
		Description: "Message or request content. Expressions are supported.",
		Required:    true,
	},
	{
		Name:        "attachmentPath",
		DisplayName: "Attachment File Path (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/report.pdf",
		Description: "Local file to attach",
	},
}

func init() {
	Properties = append(Properties, model.PropertyDefinition{Name: "bcc", DisplayName: "BCC", Type: "string", Description: "Recipients that do not appear in the message headers"})
	for i := range Properties {
		if Properties[i].Name == "password" {
			Properties[i].Type = "password"
		}
	}
}

func init() {
	Properties = append(Properties, model.PropertyDefinition{Name: "attachments", DisplayName: "Attachments", Type: "collection", Properties: []model.PropertyDefinition{
		{Name: "source", DisplayName: "Source", Type: "options", Default: "binary", Options: []model.PropertyOption{{Name: "Input binary field", Value: "binary"}, {Name: "File path", Value: "path"}}},
		{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", Required: true, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"source": {"binary"}}}},
		{Name: "filePath", DisplayName: "File path", Type: "string", Required: true, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"source": {"path"}}}},
	}})
}

func init() {
	for i := range Properties {
		if Properties[i].Name == "bodyType" {
			Properties[i].Options = append(Properties[i].Options, model.PropertyOption{Name: "Text and HTML", Value: "both"})
		}
	}
	Properties = append(Properties,
		model.PropertyDefinition{Name: "replyTo", DisplayName: "Reply to", Type: "string", Placeholder: "reply@example.com"},
		model.PropertyDefinition{Name: "binaryProperties", DisplayName: "Binary attachments", Type: "string", Placeholder: "report, image", Description: "Input binary fields, separated by commas. Files remain on disk."},
		model.PropertyDefinition{Name: "plainBody", DisplayName: "Plain text body", Type: "textarea", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"bodyType": {"both"}}}},
		model.PropertyDefinition{Name: "tlsMode", DisplayName: "TLS mode", Type: "options", Default: "auto", Options: []model.PropertyOption{{Name: "Automatic", Value: "auto"}, {Name: "TLS", Value: "tls"}, {Name: "Require STARTTLS", Value: "starttls"}, {Name: "None", Value: "none"}}},
	)
}
