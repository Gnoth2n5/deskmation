package slack

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Slack Webhook
var Properties = []model.PropertyDefinition{
	{
		Name:        "webhookUrl",
		DisplayName: "Webhook URL",
		Type:        "password",
		Default:     "",
		Placeholder: "https://hooks.slack.com/services/...",
		Description: "Incoming webhook URL. A saved credential is recommended.",
		Required:    true,
	},
	{
		Name:        "text",
		DisplayName: "Message Text",
		Type:        "string",
		Default:     "",
		Placeholder: "Message text with Slack formatting or expressions",
		Description: "Message text. Expressions are supported.",
		Required:    true,
	},
	{
		Name:        "channel",
		DisplayName: "Channel Override (Optional)",
		Type:        "string",
		Default:     "",
		Placeholder: "#alerts",
		Description: "Channel override, if the webhook supports it",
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
		Name:        "iconEmoji",
		DisplayName: "Icon Emoji (Optional)",
		Type:        "string",
		Default:     ":robot_face:",
		Placeholder: ":rocket:",
		Description: "Emoji for the webhook message",
	},
}

func init() {
	for i := range Properties {
		if Properties[i].Name == "text" || Properties[i].Name == "content" {
			Properties[i].Required = false
		}
	}
	Properties = append(Properties,
		model.PropertyDefinition{Name: "blocks", DisplayName: "Blocks", Type: "json", Placeholder: `[{"type":"section","text":{"type":"mrkdwn","text":"Execution completed"}}]`, Description: "Use Block Kit JSON. Incoming webhooks keep their configured channel, name, and icon."},
		model.PropertyDefinition{Name: "retryOnRateLimit", DisplayName: "Retry rate limits", Type: "boolean", Default: false, Description: "Retry only a rate-limit response. Wait for the service delay. Other errors stop execution."},
	)
}
