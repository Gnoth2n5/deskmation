package slack

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Slack Webhook
var Properties = []model.PropertyDefinition{
	{
		Name:        "webhookUrl",
		DisplayName: "Webhook URL",
		Type:        "string",
		Default:     "",
		Placeholder: "https://hooks.slack.com/services/...",
		Description: "URL Incoming Webhook của Slack Workspace",
		Required:    true,
	},
	{
		Name:        "text",
		DisplayName: "Message Text",
		Type:        "string",
		Default:     "",
		Placeholder: "Nội dung tin nhắn thông báo (hỗ trợ mrkdwn Slack và biểu thức)",
		Description: "Nội dung tin nhắn cần gửi vào kênh Slack",
		Required:    true,
	},
	{
		Name:        "channel",
		DisplayName: "Channel Override (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "#alerts hoặc @username",
		Description: "Kênh hoặc người nhận chỉ định (ghi đè kênh mặc định của webhook)",
	},
	{
		Name:        "username",
		DisplayName: "Bot Username (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "Deskmation Bot",
		Description: "Tên hiển thị bot gửi tin nhắn",
	},
	{
		Name:        "iconEmoji",
		DisplayName: "Icon Emoji (Optional)",
		Type:        "string",
		Default:     ":robot_face:",
		Placeholder: ":rocket: hoặc :warning:",
		Description: "Mã emoji đại diện cho bot",
	},
}

