package desktopnotification

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Desktop Notification
var Properties = []model.PropertyDefinition{
	{
		Name:        "title",
		DisplayName: "Notification Title",
		Type:        "string",
		Default:     "Deskmation",
		Placeholder: "Backup completed",
		Description: "Notification or message title",
		Required:    true,
	},
	{
		Name:        "message",
		DisplayName: "Message",
		Type:        "textarea",
		Default:     "",
		Placeholder: "Processed {{ $json.count }} items",
		Description: "Notification text. Expressions are supported.",
		Required:    true,
	},
	{
		Name:        "sound",
		DisplayName: "Play Sound",
		Type:        "boolean",
		Default:     true,
		Description: "Play a notification sound",
	},
}

