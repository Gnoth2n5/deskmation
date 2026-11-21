package filesystem

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node File System
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "read",
		Description: "Operation to perform",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Read Text / JSON File", Value: "read"},
			{Name: "Read Binary File (Image, PDF, Zip)", Value: "readBinary"},
			{Name: "Write Text File", Value: "write"},
			{Name: "Write Binary File (Save from Stream)", Value: "writeBinary"},
			{Name: "Append to Text File", Value: "append"},
			{Name: "List Directory Files", Value: "list"},
			{Name: "Copy File", Value: "copy"},
			{Name: "Delete File / Folder", Value: "delete"},
		},
	},
	{
		Name:        "filePath",
		DisplayName: "File / Folder Path",
		Type:        "string",
		Default:     "",
		Placeholder: "C:\\Users\\User\\Documents\\file.pdf",
		Description: "Local file or folder path",
		Required:    true,
	},
	{
		Name:        "destinationPath",
		DisplayName: "Destination Path",
		Type:        "string",
		Default:     "",
		Placeholder: "C:\\Users\\User\\Documents\\backup\\file.pdf",
		Description: "Destination file or folder path",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"copy"},
			},
		},
	},
	{
		Name:        "content",
		DisplayName: "File Content",
		Type:        "textarea",
		Default:     "",
		Placeholder: "Text to write",
		Description: "Text to write. Expressions are supported.",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"write", "append"},
			},
		},
	},
}

func init() {
	Properties = append(Properties,
		model.PropertyDefinition{Name: "executeMode", DisplayName: "Execution mode", Type: "options", Default: "once", Options: []model.PropertyOption{{Name: "First input item", Value: "once"}, {Name: "Each input item", Value: "eachItem"}}},
		model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"writeBinary"}}}},
	)
}
