package wait

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Wait
var Properties = []model.PropertyDefinition{
	{
		Name:        "amount",
		DisplayName: "Wait Amount",
		Type:        "number",
		Default:     5,
		Description: "Thời gian tạm dừng quy trình",
		Required:    true,
	},
	{
		Name:        "unit",
		DisplayName: "Unit",
		Type:        "options",
		Default:     "seconds",
		Description: "Đơn vị thời gian",
		Options: []model.PropertyOption{
			{Name: "Seconds", Value: "seconds"},
			{Name: "Milliseconds", Value: "milliseconds"},
			{Name: "Minutes", Value: "minutes"},
		},
	},
}

