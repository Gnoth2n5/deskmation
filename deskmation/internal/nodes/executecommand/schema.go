package executecommand

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Execute Command
var Properties = []model.PropertyDefinition{
	{
		Name:        "command",
		DisplayName: "Command",
		Type:        "textarea",
		Default:     "echo 'Hello from Deskmation'",
		Placeholder: "python script.py hoặc git status hoặc ls -la",
		Description: "Câu lệnh hệ điều hành cần thực thi (hỗ trợ biểu thức {{ $json.field }})",
		Required:    true,
	},
	{
		Name:        "shell",
		DisplayName: "Shell",
		Type:        "options",
		Default:     "default",
		Description: "Trình bao thực thi lệnh",
		Options: []model.PropertyOption{
			{Name: "Default System Shell", Value: "default"},
			{Name: "Bash", Value: "bash"},
			{Name: "Sh", Value: "sh"},
			{Name: "Command Prompt (cmd.exe)", Value: "cmd"},
			{Name: "PowerShell", Value: "powershell"},
		},
	},
	{
		Name:        "cwd",
		DisplayName: "Working Directory",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/folder hoặc C:\\Projects",
		Description: "Thư mục làm việc khi chạy lệnh (để trống để dùng thư mục hiện tại)",
	},
	{
		Name:        "timeout",
		DisplayName: "Timeout (Seconds)",
		Type:        "number",
		Default:     60,
		Description: "Thời gian tối đa cho phép chạy (giây, mặc định 60s)",
	},
	{
		Name:        "continueOnError",
		DisplayName: "Continue On Error",
		Type:        "boolean",
		Default:     false,
		Description: "Tiếp tục luồng dữ liệu ngay cả khi câu lệnh trả về exit code khác 0",
	},
}

