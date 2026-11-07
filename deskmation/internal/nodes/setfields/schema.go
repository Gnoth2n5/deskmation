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
		DisplayName: "Fields (Key - Value Builder)",
		Type:        "fixedCollection",
		Placeholder: "Field Name (vd: userId, status)",
		Description: "Fields to add or update. Values support expressions and JSON types.",
	},
	{
		Name:        "fields",
		DisplayName: "Raw JSON Fields (Optional)",
		Type:        "textarea",
		Default:     "",
		Placeholder: `{"status": "processed", "flag": true}`,
		Description: "Additional fields as a JSON object",
	},
}
