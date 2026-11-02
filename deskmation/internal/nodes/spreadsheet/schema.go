package spreadsheet

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Spreadsheet File
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "readFromFile",
		Description: "Thao tác đọc hoặc ghi tệp bảng tính (Excel / CSV)",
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
		Placeholder: "/path/to/data.xlsx hoặc C:\\Users\\User\\report.csv",
		Description: "Đường dẫn tới tệp tin Excel (.xlsx) hoặc CSV",
		Required:    true,
	},
	{
		Name:        "fileFormat",
		DisplayName: "Format",
		Type:        "options",
		Default:     "auto",
		Description: "Định dạng tệp tin: Tự động nhận diện qua phần mở rộng, hoặc chỉ định",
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
		Description: "Tên trang tính cần thao tác (chỉ áp dụng cho tệp Excel)",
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
		Description: "Chỉ số dòng tiêu đề chứa tên các cột (mặc định dòng 1)",
	},
}

