package mysql

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node MySQL
var Properties = []model.PropertyDefinition{
	{
		Name:        "connectionString",
		DisplayName: "DSN / Connection String (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "root:secret@tcp(localhost:3306)/mydb?parseTime=true",
		Description: "Chuỗi DSN kết nối trực tiếp. Nếu để trống, sẽ dùng các trường host, port, database bên dưới.",
	},
	{
		Name:        "host",
		DisplayName: "Host",
		Type:        "string",
		Default:     "localhost",
		Placeholder: "localhost hoặc 127.0.0.1",
		Description: "Địa chỉ máy chủ MySQL / MariaDB",
	},
	{
		Name:        "port",
		DisplayName: "Port",
		Type:        "number",
		Default:     3306,
		Placeholder: "3306",
		Description: "Cổng kết nối MySQL (mặc định 3306)",
	},
	{
		Name:        "database",
		DisplayName: "Database",
		Type:        "string",
		Default:     "",
		Placeholder: "my_database",
		Description: "Tên cơ sở dữ liệu",
	},
	{
		Name:        "user",
		DisplayName: "User",
		Type:        "string",
		Default:     "root",
		Placeholder: "root",
		Description: "Tên người dùng đăng nhập",
	},
	{
		Name:        "password",
		DisplayName: "Password",
		Type:        "string",
		Default:     "",
		Placeholder: "••••••••",
		Description: "Mật khẩu đăng nhập (khuyến khích dùng Credential Vault)",
	},
	{
		Name:        "query",
		DisplayName: "SQL Query",
		Type:        "string",
		Default:     "SELECT 1;",
		Placeholder: "SELECT * FROM orders WHERE status = 'pending';",
		Description: "Câu lệnh SQL cần thực thi (SELECT, INSERT, UPDATE, DELETE, v.v.)",
		Required:    true,
	},
}

