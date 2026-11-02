package sqlite

import "deskmation/internal/model"

// Properties defines configuration properties for SQLite node
var Properties = []model.PropertyDefinition{
	{
		Name:        "databasePath",
		DisplayName: "Database File Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/database.db hoặc C:\\data\\sqlite.db",
		Description: "Đường dẫn tuyệt đối hoặc tương đối tới tệp tin cơ sở dữ liệu SQLite",
		Required:    true,
	},
	{
		Name:        "query",
		DisplayName: "SQL Query",
		Type:        "string",
		Default:     "SELECT 1;",
		Placeholder: "SELECT * FROM users WHERE active = 1;",
		Description: "Câu lệnh SQL cần thực thi (hỗ trợ SELECT, INSERT, UPDATE, DELETE, v.v.)",
		Required:    true,
	},
}

