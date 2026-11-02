package localfiletrigger

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Local File Trigger
var Properties = []model.PropertyDefinition{
	{
		Name:        "folderPath",
		DisplayName: "Folder Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/watch hoặc C:\\Users\\User\\Downloads",
		Description: "Đường dẫn thư mục trên máy tính cần theo dõi tệp tin",
		Required:    true,
	},
	{
		Name:        "events",
		DisplayName: "Events to Watch",
		Type:        "string",
		Default:     "create,write",
		Placeholder: "create, write, remove, rename",
		Description: "Các sự kiện cần lắng nghe, phân cách bởi dấu phẩy (create, write, remove, rename)",
	},
	{
		Name:        "fileFilter",
		DisplayName: "File Filter (Glob Pattern)",
		Type:        "string",
		Default:     "",
		Placeholder: "*.xlsx, *.pdf, *.csv hoặc để trống",
		Description: "Mẫu bộ lọc định dạng file (ví dụ: *.pdf, *.png, để trống để nhận tất cả tệp)",
	},
	{
		Name:        "debounceMs",
		DisplayName: "Debounce (ms)",
		Type:        "number",
		Default:     500,
		Description: "Thời gian chờ ổn định sau khi tệp tin được ghi xong (mặc định 500ms)",
	},
}

