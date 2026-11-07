package localfiletrigger

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Local File Trigger
var Properties = []model.PropertyDefinition{
	{
		Name:        "folderPath",
		DisplayName: "Folder Path",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/watch",
		Description: "Folder to watch",
		Required:    true,
	},
	{
		Name:        "events",
		DisplayName: "Events to Watch",
		Type:        "string",
		Default:     "create,write",
		Placeholder: "create, write, remove, rename",
		Description: "Comma-separated events: create, write, remove, rename",
	},
	{
		Name:        "fileFilter",
		DisplayName: "File Filter (Glob Pattern)",
		Type:        "string",
		Default:     "",
		Placeholder: "*.xlsx, *.pdf, *.csv",
		Description: "Glob pattern to match files. Leave empty to watch all files.",
	},
	{
		Name:        "debounceMs",
		DisplayName: "Debounce (ms)",
		Type:        "number",
		Default:     500,
		Description: "Wait for file changes to settle, in milliseconds",
	},
}

