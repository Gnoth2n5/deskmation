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

func init() {
	for i := range Properties {
		if Properties[i].Name == "text" || Properties[i].Name == "content" {
			Properties[i].Required = false
		}
	}
	Properties = append(Properties,
		model.PropertyDefinition{Name: "embeds", DisplayName: "Embeds", Type: "json", Placeholder: `[{"title":"Report","description":"Execution completed"}]`},
		model.PropertyDefinition{Name: "allowedMentions", DisplayName: "Allowed mentions", Type: "json", Placeholder: `{"parse":[]}`},
		model.PropertyDefinition{Name: "sendBinary", DisplayName: "Send binary file", Type: "boolean", Default: false},
		model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sendBinary": {true}}}},
		model.PropertyDefinition{Name: "retryOnRateLimit", DisplayName: "Retry rate limits", Type: "boolean", Default: false, Description: "Retry only a rate-limit response. Wait for the service delay. Other errors stop execution."},
	)
}
