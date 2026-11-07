package discord

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Discord Webhook
var Properties = []model.PropertyDefinition{
	{
		Name:        "webhookUrl",
		DisplayName: "Webhook URL",
		Type:        "password",
		Default:     "",
		Placeholder: "https://discord.com/api/webhooks/...",
		Description: "Incoming webhook URL. A saved credential is recommended.",
		Required:    true,
	},
	{
		Name:        "content",
		DisplayName: "Message Content",
		Type:        "string",
		Default:     "",
		Placeholder: "Text to write",
		Description: "Text to write. Expressions are supported.",
		Required:    true,
	},
	{
		Name:        "username",
		DisplayName: "Bot Username (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "Deskmation Bot",
		Description: "Display name for the webhook message",
	},
	{
		Name:        "avatarUrl",
		DisplayName: "Avatar URL (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "https://example.com/avatar.png",
		Description: "Image URL for the webhook avatar",
	},
	{
		Name:        "tts",
		DisplayName: "Text to Speech (TTS)",
		Type:        "boolean",
		Default:     false,
		Description: "Read the message aloud",
	},
}

