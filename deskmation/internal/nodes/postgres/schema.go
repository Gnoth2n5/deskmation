package postgres

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node PostgreSQL
var Properties = []model.PropertyDefinition{
	{
		Name:        "connectionString",
		DisplayName: "Connection URL (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "postgres://user:password@localhost:5432/mydb?sslmode=disable",
		Description: "Chuỗi kết nối trực tiếp URL. Nếu để trống, sẽ dùng các trường host, port, database bên dưới.",
	},
	{
		Name:        "host",
		DisplayName: "Host",
		Type:        "string",
		Default:     "localhost",
		Placeholder: "localhost hoặc 192.168.1.100",
		Description: "Địa chỉ máy chủ PostgreSQL",
	},
	{
		Name:        "port",
		DisplayName: "Port",
		Type:        "number",
		Default:     5432,
		Placeholder: "5432",
		Description: "Cổng kết nối PostgreSQL (mặc định 5432)",
	},
	{
		Name:        "database",
		DisplayName: "Database",
		Type:        "string",
		Default:     "postgres",
		Placeholder: "postgres",
		Description: "Tên cơ sở dữ liệu",
	},
	{
		Name:        "user",
		DisplayName: "User",
		Type:        "string",
		Default:     "postgres",
		Placeholder: "postgres",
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
		Name:        "sslMode",
		DisplayName: "SSL Mode",
		Type:        "options",
		Default:     "disable",
		Description: "Chế độ bảo mật kết nối SSL",
		Options: []model.PropertyOption{
			{Name: "Disable", Value: "disable"},
			{Name: "Require", Value: "require"},
			{Name: "Verify CA", Value: "verify-ca"},
			{Name: "Verify Full", Value: "verify-full"},
		},
	},
	{
		Name:        "query",
		DisplayName: "SQL Query",
		Type:        "string",
		Default:     "SELECT 1;",
		Placeholder: "SELECT * FROM users WHERE active = true;",
		Description: "Câu lệnh SQL cần thực thi (SELECT, INSERT, UPDATE, DELETE, v.v.)",
		Required:    true,
	},
}

