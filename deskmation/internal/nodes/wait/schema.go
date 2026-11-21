package wait

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Wait
var Properties = []model.PropertyDefinition{
	{
		Name:        "amount",
		DisplayName: "Wait Amount",
		Type:        "number",
		Default:     5,
		Description: "Duration or amount to add or subtract",
		Required:    true,
	},
	{
		Name:        "unit",
		DisplayName: "Unit",
		Type:        "options",
		Default:     "seconds",
		Description: "Time unit",
		Options: []model.PropertyOption{
			{Name: "Seconds", Value: "seconds"},
			{Name: "Milliseconds", Value: "milliseconds"},
			{Name: "Minutes", Value: "minutes"},
		},
	},
}

func init() {
	Properties = append(Properties, model.PropertyDefinition{Name: "mode", DisplayName: "Wait for", Type: "options", Default: "interval", Options: []model.PropertyOption{{Name: "Time interval", Value: "interval"}, {Name: "Specific date", Value: "until"}, {Name: "Webhook call", Value: "webhook"}, {Name: "Form submission", Value: "form"}}}, model.PropertyDefinition{Name: "dateTime", DisplayName: "Wait until", Type: "string", Placeholder: "2026-11-08T09:00:00+07:00", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"until"}}}},
		model.PropertyDefinition{Name: "formTitle", DisplayName: "Form title", Type: "string", Default: "Continue workflow", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"form"}}}},
		model.PropertyDefinition{Name: "formFields", DisplayName: "Form fields", Type: "collection", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"form"}}}, Properties: []model.PropertyDefinition{
			{Name: "name", DisplayName: "Field name", Type: "string", Required: true},
			{Name: "label", DisplayName: "Label", Type: "string"},
			{Name: "type", DisplayName: "Field type", Type: "options", Default: "text", Options: []model.PropertyOption{{Name: "Text", Value: "text"}, {Name: "Number", Value: "number"}, {Name: "Email", Value: "email"}, {Name: "Checkbox", Value: "checkbox"}}},
			{Name: "required", DisplayName: "Required", Type: "boolean", Default: false},
		}})
	for i := range Properties {
		if Properties[i].Name == "amount" || Properties[i].Name == "unit" {
			Properties[i].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"mode": {"interval"}}}
		}
	}
}
