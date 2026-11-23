package executecommand

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Execute Command
var Properties = []model.PropertyDefinition{
	{
		Name:        "command",
		DisplayName: "Command",
		Type:        "textarea",
		Default:     "echo 'Hello from Deskmation'",
		Placeholder: "python script.py",
		Description: "Shell command to run. Expressions are supported.",
		Required:    true,
	},
	{
		Name:        "shell",
		DisplayName: "Shell",
		Type:        "options",
		Default:     "default",
		Description: "Shell to use for this command",
		Options: []model.PropertyOption{
			{Name: "Default System Shell", Value: "default"},
			{Name: "Bash", Value: "bash"},
			{Name: "Sh", Value: "sh"},
			{Name: "Command Prompt (cmd.exe)", Value: "cmd"},
			{Name: "PowerShell", Value: "powershell"},
		},
	},
	{
		Name:        "cwd",
		DisplayName: "Working Directory",
		Type:        "string",
		Default:     "",
		Placeholder: "/path/to/folder",
		Description: "Working directory for the command",
	},
	{
		Name:        "timeout",
		DisplayName: "Timeout (Seconds)",
		Type:        "number",
		Default:     60,
		Description: "Maximum execution time in seconds",
	},
	{
		Name:        "continueOnError",
		DisplayName: "Allow a non-zero exit code",
		Type:        "boolean",
		Default:     false,
		Description: "Keep stdout, stderr, and the exit code when a command fails. Execution errors still use the On error setting.",
	},
}
