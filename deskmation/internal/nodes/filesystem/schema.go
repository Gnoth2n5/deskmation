package filesystem

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node File System
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "read",
		Description: "Thao tác với tệp tin và thư mục trên máy tính",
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
		Placeholder: "C:\\Users\\User\\Documents\\file.pdf hoặc /tmp/data",
		Description: "Đường dẫn nguồn tới tệp tin hoặc thư mục",
		Required:    true,
	},
	{
		Name:        "destinationPath",
		DisplayName: "Destination Path",
		Type:        "string",
		Default:     "",
		Placeholder: "C:\\Users\\User\\Documents\\backup\\file.pdf",
		Description: "Đường dẫn đích (sử dụng khi Copy tệp)",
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
		Placeholder: "Nội dung văn bản ghi vào tệp...",
		Description: "Nội dung văn bản ghi vào tệp (hỗ trợ biểu thức {{ $json }})",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"write", "append"},
			},
		},
	},
}
