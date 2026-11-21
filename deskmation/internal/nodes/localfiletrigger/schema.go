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

func init() {
	Properties = append(Properties,
		model.PropertyDefinition{Name: "recursive", DisplayName: "Watch subfolders", Type: "boolean", Default: false},
		model.PropertyDefinition{Name: "maxDepth", DisplayName: "Maximum folder depth", Type: "number", Default: 3, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"recursive": {true}}}},
		model.PropertyDefinition{Name: "ignorePatterns", DisplayName: "Ignore patterns", Type: "string", Placeholder: "*.tmp, .git", Description: "Comma-separated glob patterns for file and folder names."},
	)
}
