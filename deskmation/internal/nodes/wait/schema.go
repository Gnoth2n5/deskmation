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

