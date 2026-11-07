package spreadsheet

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Spreadsheet File
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "readFromFile",
		Description: "Operation to perform",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Read from File (Excel / CSV -> Items)", Value: "readFromFile"},
			{Name: "Write to File (Items -> Excel / CSV)", Value: "writeToFile"},
		},
	},
	{
		Name:        "filePath",
		DisplayName: "File Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/data.xlsx",
		Description: "Local file or folder path",
		Required:    true,
	},
	{
		Name:        "fileFormat",
		DisplayName: "Format",
		Type:        "options",
		Default:     "auto",
		Description: "File format. Auto detects CSV or XLSX from the extension.",
		Options: []model.PropertyOption{
			{Name: "Auto Detect (.xlsx / .csv)", Value: "auto"},
			{Name: "Excel (.xlsx)", Value: "xlsx"},
			{Name: "CSV (.csv)", Value: "csv"},
		},
	},
	{
		Name:        "sheetName",
		DisplayName: "Sheet Name",
		Type:        "string",
		Default:     "Sheet1",
		Placeholder: "Sheet1",
		Description: "Excel sheet to read or write",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"fileFormat": {"auto", "xlsx"},
			},
		},
	},
	{
		Name:        "headerRow",
		DisplayName: "Header Row",
		Type:        "number",
		Default:     1,
		Description: "Row containing column names. The first row is 1.",
	},
}

