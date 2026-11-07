package code

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Code
var Properties = []model.PropertyDefinition{
	{
		Name:        "mode",
		DisplayName: "Mode",
		Type:        "options",
		Default:     "all",
		Description: "Select how to process the input",
		Options: []model.PropertyOption{
			{Name: "Run Once for All Items", Value: "all"},
			{Name: "Run Once for Each Item", Value: "eachItem"},
		},
	},
	{
		Name:        "jsCode",
		DisplayName: "JavaScript Code",
		Type:        "textarea",
		Default: `// Use $input.all() for a batch or $json for the current item.
// Keep each item wrapper to preserve its binary data.
if (typeof $itemIndex !== 'undefined') {
  return { json: $json, binary: $binary };
}
return $input.all().map(item => ({
  ...item,
  json: { ...item.json, processedAt: $now.iso }
}));`,
		Placeholder: "// Enter JavaScript here",
		Description: "JavaScript to process items. No Node.js installation is needed.",
		Required:    true,
	},
}
