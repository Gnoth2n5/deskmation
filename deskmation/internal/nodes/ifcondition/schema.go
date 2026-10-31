package ifcondition

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node If Condition
var Properties = []model.PropertyDefinition{
	{
		Name:        "field",
		DisplayName: "Field Path",
		Type:        "string",
		Default:     "statusCode",
		Placeholder: "data.status hoặc statusCode",
		Description: "Tên trường JSON cần kiểm tra từ input",
		Required:    true,
	},
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "equals",
		Description: "Phép so sánh logic",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Equals (==)", Value: "equals"},
			{Name: "Not Equals (!=)", Value: "notEquals"},
			{Name: "Contains", Value: "contains"},
			{Name: "Not Contains", Value: "notContains"},
			{Name: "Greater Than (>)", Value: "greaterThan"},
			{Name: "Less Than (<)", Value: "lessThan"},
			{Name: "Is Empty", Value: "isEmpty"},
			{Name: "Is Not Empty", Value: "isNotEmpty"},
		},
	},
	{
		Name:        "value",
		DisplayName: "Compare Value",
		Type:        "string",
		Default:     "200",
		Placeholder: "Giá trị đối chiếu",
		Description: "Giá trị để so sánh với Field",
		DisplayOptions: &model.DisplayOptions{
			Hide: map[string][]interface{}{
				"operation": {"isEmpty", "isNotEmpty"},
			},
		},
	},
}
