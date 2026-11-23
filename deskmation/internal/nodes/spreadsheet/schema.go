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

func init() {
	for i := range Properties {
		if Properties[i].Name == "filePath" {
			Properties[i].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"path"}}}
		}
	}
	Properties = append(Properties,
		model.PropertyDefinition{Name: "sourceMode", DisplayName: "File source", Type: "options", Default: "path", Options: []model.PropertyOption{{Name: "File path", Value: "path"}, {Name: "Binary data", Value: "binary"}}},
		model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data"},
		model.PropertyDefinition{Name: "delimiter", DisplayName: "CSV delimiter", Type: "string", Default: ","},
		model.PropertyDefinition{Name: "encoding", DisplayName: "CSV encoding", Type: "options", Default: "utf8", Options: []model.PropertyOption{{Name: "UTF-8", Value: "utf8"}, {Name: "UTF-8 with BOM", Value: "utf8bom"}}},
		model.PropertyDefinition{Name: "readAsString", DisplayName: "Keep cell values as strings", Type: "boolean", Default: false, Description: "Keep identifiers, leading zeros, and original text"},
		model.PropertyDefinition{Name: "range", DisplayName: "Excel range", Type: "string", Placeholder: "A1:D100"},
	)
}

func init() {
	for i := range Properties {
		field := &Properties[i]
		switch field.Name {
		case "binaryProperty":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"readFromFile"}, "sourceMode": {"binary"}}}
		case "headerRow", "readAsString":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"readFromFile"}}}
		case "range":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"readFromFile"}, "fileFormat": {"auto", "xlsx"}}}
		case "delimiter":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"fileFormat": {"auto", "csv"}}}
		case "encoding":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"writeToFile"}, "fileFormat": {"auto", "csv"}}}
		}
	}
}
