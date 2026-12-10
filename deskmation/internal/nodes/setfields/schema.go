package setfields

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Set Fields
var Properties = []model.PropertyDefinition{
	{
		Name:        "mode",
		DisplayName: "Mode",
		Type:        "options",
		Default:     "append",
		Description: "Select how to process the input",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Append / Update Existing Fields", Value: "append"},
			{Name: "Replace Entire JSON Object", Value: "replace"},
		},
	},
	{
		Name:        "fieldsList",
		DisplayName: "Fields",
		Type:        "fixedCollection",
		Placeholder: "status",
		Description: "Fields to add or update. Values support expressions and JSON types.",
	},
	{
		Name:        "fields",
		DisplayName: "Fields (JSON)",
		Type:        "textarea",
		Default:     "",
		Placeholder: `{"status": "processed", "flag": true}`,
		Description: "Additional fields as a JSON object",
	},
}

func init() {
	Properties = append(Properties,
		model.PropertyDefinition{Name: "includeFields", DisplayName: "Keep input fields", Type: "string", Description: "Comma-separated field paths. Leave empty to keep all input fields."},
		model.PropertyDefinition{Name: "excludeFields", DisplayName: "Remove input fields", Type: "string"},
		model.PropertyDefinition{Name: "assignments", DisplayName: "Typed assignments", Type: "collection", Properties: []model.PropertyDefinition{
			{Name: "name", DisplayName: "Field path", Type: "string", Required: true},
			{Name: "type", DisplayName: "Type", Type: "options", Default: "string", Options: []model.PropertyOption{{Name: "String", Value: "string"}, {Name: "Number", Value: "number"}, {Name: "Boolean", Value: "boolean"}, {Name: "Object", Value: "object"}, {Name: "Array", Value: "array"}}},
			{Name: "stringValue", DisplayName: "Value", Type: "string", Default: "", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"type": {"string"}}}},
			{Name: "numberValue", DisplayName: "Value", Type: "number", Default: 0, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"type": {"number"}}}},
			{Name: "booleanValue", DisplayName: "Value", Type: "boolean", Default: false, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"type": {"boolean"}}}},
			{Name: "jsonValue", DisplayName: "Value", Type: "json", Default: "{}", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"type": {"object", "array"}}}},
		}},
	)
}

func init() {
	for i := range Properties {
		field := &Properties[i]
		switch field.Name {
		case "assignments":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"fieldEditor": {nil, "", "manual", "combined"}}}
		case "fieldsList":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"fieldEditor": {nil, "", "combined"}}}
		case "fields":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"fieldEditor": {nil, "", "json", "combined"}}}
		}
	}
}
