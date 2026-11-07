package compression

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Compression
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "zip",
		Description: "Operation to perform",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Zip (Compress Folder / File)", Value: "zip"},
			{Name: "Unzip (Extract .zip Archive)", Value: "unzip"},
			{Name: "Gzip (Compress Single File)", Value: "gzip"},
			{Name: "Gunzip (Decompress .gz File)", Value: "gunzip"},
		},
	},
	{
		Name:        "sourcePath",
		DisplayName: "Source Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/source.txt",
		Description: "Source file or folder path",
		Required:    true,
	},
	{
		Name:        "destinationPath",
		DisplayName: "Destination Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/archive.zip",
		Description: "Destination file or folder path",
		Required:    true,
	},
}

func init() {
	for i := range Properties {
		if Properties[i].Name == "sourcePath" || Properties[i].Name == "destinationPath" {
			Properties[i].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"path"}}}
		}
	}
	Properties = append(Properties, model.PropertyDefinition{Name: "sourceMode", DisplayName: "Input source", Type: "options", Default: "path", Options: []model.PropertyOption{{Name: "File path", Value: "path"}, {Name: "Binary input", Value: "binary"}}}, model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"binary"}}}})
}
