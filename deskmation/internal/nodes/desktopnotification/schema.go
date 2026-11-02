package desktopnotification

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Desktop Notification
var Properties = []model.PropertyDefinition{
	{
		Name:        "title",
		DisplayName: "Notification Title",
		Type:        "string",
		Default:     "Deskmation",
		Placeholder: "Sao lưu thành công! hoặc Cảnh báo",
		Description: "Tiêu đề của thông báo trên màn hình máy tính (hỗ trợ biểu thức {{ $json }})",
		Required:    true,
	},
	{
		Name:        "message",
		DisplayName: "Message",
		Type:        "textarea",
		Default:     "",
		Placeholder: "Quy trình đã hoàn tất xử lý {{ $json.count }} mục dữ liệu.",
		Description: "Nội dung chi tiết thông báo hiển thị tới người dùng",
		Required:    true,
	},
	{
		Name:        "sound",
		DisplayName: "Play Sound",
		Type:        "boolean",
		Default:     true,
		Description: "Phát âm thanh cảnh báo của hệ điều hành khi gửi thông báo",
	},
}

