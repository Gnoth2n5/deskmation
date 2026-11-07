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
