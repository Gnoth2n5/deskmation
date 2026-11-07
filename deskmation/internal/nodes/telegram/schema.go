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

