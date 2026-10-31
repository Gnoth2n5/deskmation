package setfields

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Set Fields
var Properties = []model.PropertyDefinition{
	{
		Name:        "mode",
		DisplayName: "Mode",
		Type:        "options",
		Default:     "append",
		Description: "Cách xử lý các trường dữ liệu",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Append / Update Existing Fields", Value: "append"},
			{Name: "Replace Entire JSON Object", Value: "replace"},
		},
	},
	{
		Name:        "fields",
		DisplayName: "Fields (JSON Object)",
		Type:        "textarea",
		Default:     "{}",
		Placeholder: `{"status": "processed", "flag": true}`,
		Description: "Các trường dữ liệu JSON cần gán thêm hoặc ghi đè",
		Required:    true,
	},
}
