package telegram

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Telegram
var Properties = []model.PropertyDefinition{
	{
		Name:        "botToken",
		DisplayName: "Bot Token",
		Type:        "password",
		Default:     "",
		Placeholder: "123456789:ABCdefGHIjklMNOpqrSTUvwxYZ",
		Description: "Telegram bot token from BotFather. A saved credential is recommended.",
	},
	{
		Name:        "chatId",
		DisplayName: "Chat ID",
		Type:        "string",
		Default:     "",
		Placeholder: "123456789",
		Description: "User, group, or channel ID",
		Required:    true,
	},
	{
		Name:        "text",
		DisplayName: "Message Text",
		Type:        "string",
		Default:     "",
		Placeholder: "Message text with HTML, Markdown, or expressions",
		Description: "Message text. Expressions are supported.",
		Required:    true,
	},
	{
		Name:        "parseMode",
		DisplayName: "Parse Mode",
		Type:        "options",
		Default:     "HTML",
		Description: "Message formatting mode",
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
		Description: "Send the message without a notification sound",
	},
}

func init() {
	for i := range Properties {
		if Properties[i].Name == "text" || Properties[i].Name == "content" {
			Properties[i].Required = false
		}
	}
	Properties = append(Properties,
		model.PropertyDefinition{Name: "operation", DisplayName: "Operation", Type: "options", Default: "sendMessage", Options: []model.PropertyOption{{Name: "Send text", Value: "sendMessage"}, {Name: "Send document", Value: "sendDocument"}, {Name: "Send photo", Value: "sendPhoto"}}},
		model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Hide: map[string][]interface{}{"operation": {"sendMessage"}}}},
		model.PropertyDefinition{Name: "replyParameters", DisplayName: "Reply parameters", Type: "json", Placeholder: `{"message_id":42}`},
		model.PropertyDefinition{Name: "replyMarkup", DisplayName: "Keyboard", Type: "json", Placeholder: `{"inline_keyboard":[[{"text":"Open","url":"https://example.com"}]]}`},
		model.PropertyDefinition{Name: "retryOnRateLimit", DisplayName: "Retry rate limits", Type: "boolean", Default: false, Description: "Retry only a rate-limit response. Wait for the service delay. Other errors stop execution."},
	)
}
