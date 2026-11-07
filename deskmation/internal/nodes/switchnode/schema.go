package switchnode

import (
	"deskmation/internal/model"
	"deskmation/internal/nodes/ifcondition"
)

// Properties định nghĩa tham số cho node Switch
var Properties = []model.PropertyDefinition{
	{
		Name:        "mode",
		DisplayName: "Mode",
		Type:        "options",
		Default:     "rules",
		Description: "Select how to process the input",
		Options: []model.PropertyOption{
			{Name: "Rules", Value: "rules"},
		},
	},
}

func init() {
	children := append([]model.PropertyDefinition(nil), ifcondition.Properties[1].Properties...)
	children = append(children, model.PropertyDefinition{Name: "output", DisplayName: "Output", Type: "number"})
	children = append(children, model.PropertyDefinition{Name: "id", DisplayName: "Rule ID", Type: "hidden"}, model.PropertyDefinition{Name: "label", DisplayName: "Output name", Type: "string"})
	Properties = append(Properties, model.PropertyDefinition{Name: "rules", DisplayName: "Routing rules", Type: "collection", Properties: children})
}

func init() {
	Properties = append(Properties, model.PropertyDefinition{Name: "allMatchingOutputs", DisplayName: "Send to all matching outputs", Type: "boolean", Default: false})
}
