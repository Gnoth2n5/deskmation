package filter

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Filter
var Properties = []model.PropertyDefinition{
	{
		Name:        "combinator",
		DisplayName: "Combinator",
		Type:        "options",
		Default:     "and",
		Description: "Kết hợp các điều kiện: Tất cả điều kiện (AND) hoặc Ít nhất một điều kiện (OR)",
		Options: []model.PropertyOption{
			{Name: "AND (All conditions must match)", Value: "and"},
			{Name: "OR (At least one condition matches)", Value: "or"},
		},
	},
	{
		Name:        "field",
		DisplayName: "Field Name",
		Type:        "string",
		Default:     "",
		Placeholder: "status hoặc user.age",
		Description: "Tên trường dữ liệu cần kiểm tra",
	},
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "equals",
		Description: "Phép toán so sánh",
		Options: []model.PropertyOption{
			{Name: "Equals", Value: "equals"},
			{Name: "Not Equals", Value: "notEquals"},
			{Name: "Contains", Value: "contains"},
			{Name: "Not Contains", Value: "notContains"},
			{Name: "Greater Than", Value: "greaterThan"},
			{Name: "Less Than", Value: "lessThan"},
			{Name: "Is Empty", Value: "isEmpty"},
			{Name: "Is Not Empty", Value: "isNotEmpty"},
			{Name: "Regex Match", Value: "regex"},
			{Name: "Date Before", Value: "isBefore"},
			{Name: "Date After", Value: "isAfter"},
		},
	},
	{
		Name:        "value",
		DisplayName: "Value to Compare",
		Type:        "string",
		Default:     "",
		Placeholder: "active hoặc 100",
		Description: "Giá trị kỳ vọng để so sánh (hỗ trợ biểu thức {{ $json }})",
	},
}

