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
		Description: "Đường dẫn endpoint (vd: http://localhost:5679/webhook/my-webhook hoặc /webhook-test/my-webhook)",
		Required:    true,
	},
	{
		Name:        "httpMethod",
		DisplayName: "HTTP Method",
		Type:        "options",
		Default:     "POST",
		Description: "Phương thức HTTP chấp nhận",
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
		Description: "Mã HTTP phản hồi về cho caller khi nhận được webhook",
	},
}
