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
		Name:        "fieldsList",
		DisplayName: "Fields (Key - Value Builder)",
		Type:        "fixedCollection",
		Placeholder: "Field Name (vd: userId, status)",
		Description: "Thêm các trường dữ liệu trực quan (hỗ trợ {{ $json }}, tự động nhận diện số, boolean, chuỗi)",
	},
	{
		Name:        "fields",
		DisplayName: "Raw JSON Fields (Optional)",
		Type:        "textarea",
		Default:     "",
		Placeholder: `{"status": "processed", "flag": true}`,
		Description: "Hoặc nhập trực tiếp JSON Object bổ sung",
	},
}
