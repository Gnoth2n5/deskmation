package filesystem

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node File System
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "read",
		Description: "Thao tác với tệp tin trên máy tính",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Read File", Value: "read"},
			{Name: "Write File", Value: "write"},
			{Name: "Append to File", Value: "append"},
		},
	},
	{
		Name:        "filePath",
		DisplayName: "File Path",
		Type:        "string",
		Default:     "",
		Placeholder: "C:\\Users\\User\\Desktop\\output.json hoặc /tmp/data.txt",
		Description: "Đường dẫn tuyệt đối hoặc tương đối tới tệp",
		Required:    true,
	},
	{
		Name:        "content",
		DisplayName: "File Content",
		Type:        "textarea",
		Default:     "",
		Placeholder: "Nội dung cần ghi vào file...",
		Description: "Nội dung văn bản ghi vào tệp (hỗ trợ JSON)",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"write", "append"},
			},
		},
	},
}
