package webhooktrigger

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Webhook Trigger
var Properties = []model.PropertyDefinition{
	{
		Name:        "path",
		DisplayName: "Webhook Path",
		Type:        "string",
		Default:     "my-webhook",
		Placeholder: "webhook-endpoint",
		Description: "Webhook path. Test URL uses /webhook-test/ and production uses /webhook/.",
		Required:    true,
	},
	{
		Name:        "httpMethod",
		DisplayName: "HTTP Method",
		Type:        "options",
		Default:     "POST",
		Description: "Accepted HTTP method",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "POST", Value: "POST"},
			{Name: "GET", Value: "GET"},
			{Name: "PUT", Value: "PUT"},
			{Name: "ANY", Value: "ANY"},
		},
	},
	{
		Name:        "responseCode",
		DisplayName: "Response Status Code",
		Type:        "number",
		Default:     200,
		Description: "HTTP status code returned after execution",
	},
}

func init() {
	Properties[1].Options = append(Properties[1].Options, model.PropertyOption{Name: "PATCH", Value: "PATCH"}, model.PropertyOption{Name: "DELETE", Value: "DELETE"}, model.PropertyOption{Name: "HEAD", Value: "HEAD"})
	Properties = append(Properties,
		model.PropertyDefinition{Name: "authentication", DisplayName: "Authentication", Type: "options", Default: "none", Options: []model.PropertyOption{{Name: "None", Value: "none"}, {Name: "Basic authentication", Value: "basic"}, {Name: "Header authentication", Value: "header"}}},
		model.PropertyDefinition{Name: "user", DisplayName: "Username", Type: "string", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"authentication": {"basic"}}}},
		model.PropertyDefinition{Name: "password", DisplayName: "Password", Type: "password", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"authentication": {"basic"}}}},
		model.PropertyDefinition{Name: "name", DisplayName: "Header name", Type: "string", Default: "X-API-KEY", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"authentication": {"header"}}}},
		model.PropertyDefinition{Name: "value", DisplayName: "Header value", Type: "password", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"authentication": {"header"}}}},
		model.PropertyDefinition{Name: "rawBody", DisplayName: "Keep raw body", Type: "boolean", Default: false},
		model.PropertyDefinition{Name: "responseMode", DisplayName: "Response", Type: "options", Default: "execution", Options: []model.PropertyOption{{Name: "Execution results", Value: "execution"}, {Name: "Custom JSON", Value: "custom"}}},
		model.PropertyDefinition{Name: "responseBody", DisplayName: "Response body", Type: "json", Default: `{"status":"success"}`, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"responseMode": {"custom"}}}},
		model.PropertyDefinition{Name: "responseHeaders", DisplayName: "Response headers", Type: "json", Placeholder: `{"X-Workflow":"completed"}`, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"responseMode": {"custom"}}}},
	)
}

func init() {
	Properties = append(Properties, model.PropertyDefinition{Name: "responseType", DisplayName: "Response type", Type: "options", Default: "json", Options: []model.PropertyOption{{Name: "JSON", Value: "json"}, {Name: "Text", Value: "text"}, {Name: "Binary", Value: "binary"}}}, model.PropertyDefinition{Name: "responseText", DisplayName: "Response text", Type: "textarea"}, model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Binary property", Type: "string", Default: "data"})
	for i := range Properties {
		if Properties[i].Name == "responseMode" {
			Properties[i].Options = append(Properties[i].Options, model.PropertyOption{Name: "Respond to Webhook node", Value: "node"})
		}
	}
}

func init() {
	for i := range Properties {
		field := &Properties[i]
		switch field.Name {
		case "responseType", "responseHeaders":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"responseMode": {"custom"}}}
		case "responseBody":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"responseMode": {"custom"}, "responseType": {"json"}}}
		case "responseText":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"responseMode": {"custom"}, "responseType": {"text"}}}
		case "binaryProperty":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"responseMode": {"custom"}, "responseType": {"binary"}}}
		case "responseCode":
			field.DisplayOptions = &model.DisplayOptions{Hide: map[string][]interface{}{"responseMode": {"node"}}}
		}
	}
}
