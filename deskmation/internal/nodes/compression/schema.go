package compression

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Compression
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "zip",
		Description: "Thao tác nén hoặc giải nén tệp tin",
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
		Placeholder: "/path/to/source.txt hoặc /path/to/folder",
		Description: "Đường dẫn nguồn tới tệp tin hoặc thư mục cần xử lý",
		Required:    true,
	},
	{
		Name:        "destinationPath",
		DisplayName: "Destination Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/archive.zip hoặc /path/to/extracted_dir",
		Description: "Đường dẫn đích (tệp .zip/.gz đầu ra hoặc thư mục giải nén)",
		Required:    true,
	},
}

