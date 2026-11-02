package discord

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Discord Webhook
var Properties = []model.PropertyDefinition{
	{
		Name:        "webhookUrl",
		DisplayName: "Webhook URL",
		Type:        "string",
		Default:     "",
		Placeholder: "https://discord.com/api/webhooks/...",
		Description: "URL Webhook của kênh Discord cần gửi thông báo",
		Required:    true,
	},
	{
		Name:        "content",
		DisplayName: "Message Content",
		Type:        "string",
		Default:     "",
		Placeholder: "Nội dung tin nhắn thông báo (hỗ trợ Markdown Discord và biểu thức)",
		Description: "Nội dung văn bản cần gửi (tối đa 2000 ký tự)",
		Required:    true,
	},
	{
		Name:        "username",
		DisplayName: "Bot Username (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "Deskmation Bot",
		Description: "Tên hiển thị ghi đè cho bot gửi tin nhắn",
	},
	{
		Name:        "avatarUrl",
		DisplayName: "Avatar URL (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "https://example.com/avatar.png",
		Description: "URL hình ảnh đại diện ghi đè cho bot",
	},
	{
		Name:        "tts",
		DisplayName: "Text to Speech (TTS)",
		Type:        "boolean",
		Default:     false,
		Description: "Phát âm thanh đọc tin nhắn qua Text-to-Speech trong kênh thoại",
	},
}

