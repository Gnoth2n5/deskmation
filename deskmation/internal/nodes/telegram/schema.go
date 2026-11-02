package telegram

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Telegram
var Properties = []model.PropertyDefinition{
	{
		Name:        "botToken",
		DisplayName: "Bot Token",
		Type:        "string",
		Default:     "",
		Placeholder: "123456789:ABCdefGHIjklMNOpqrSTUvwxYZ",
		Description: "Telegram Bot Token được cấp bởi @BotFather (hoặc cấu hình qua Credential Vault)",
	},
	{
		Name:        "chatId",
		DisplayName: "Chat ID",
		Type:        "string",
		Default:     "",
		Placeholder: "123456789 hoặc @channel_name",
		Description: "ID của người dùng, nhóm hoặc kênh nhận tin nhắn",
		Required:    true,
	},
	{
		Name:        "text",
		DisplayName: "Message Text",
		Type:        "string",
		Default:     "",
		Placeholder: "Nội dung tin nhắn thông báo (hỗ trợ HTML / Markdown và biểu thức)",
		Description: "Nội dung tin nhắn cần gửi",
		Required:    true,
	},
	{
		Name:        "parseMode",
		DisplayName: "Parse Mode",
		Type:        "options",
		Default:     "HTML",
		Description: "Định dạng hiển thị văn bản",
		Options: []model.PropertyOption{
			{Name: "HTML", Value: "HTML"},
			{Name: "Markdown", Value: "Markdown"},
			{Name: "MarkdownV2", Value: "MarkdownV2"},
			{Name: "Plain Text (None)", Value: "None"},
		},
	},
	{
		Name:        "disableNotification",
		DisplayName: "Silent Message",
		Type:        "boolean",
		Default:     false,
		Description: "Gửi tin nhắn trong im lặng (không rung chuông thiết bị người nhận)",
	},
}

