package switchnode

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Switch
var Properties = []model.PropertyDefinition{
	{
		Name:        "mode",
		DisplayName: "Mode",
		Type:        "options",
		Default:     "rules",
		Description: "Chế độ phân nhánh: Dựa trên các quy tắc (Rules)",
		Options: []model.PropertyOption{
			{Name: "Rules", Value: "rules"},
		},
	},
}

