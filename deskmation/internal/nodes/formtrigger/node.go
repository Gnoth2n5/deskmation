package formtrigger

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes/wait"
	"fmt"
)

func init() { node.Register(&FormTrigger{}) }

type FormTrigger struct{}

func (*FormTrigger) Descriptor() node.NodeDescriptor {
	properties := []model.PropertyDefinition{{Name: "path", DisplayName: "Form path", Type: "string", Required: true}}
	for _, p := range wait.Properties {
		if p.Name == "formTitle" || p.Name == "formFields" {
			p.DisplayOptions = nil
			properties = append(properties, p)
		}
	}
	return node.NodeDescriptor{Type: "deskmation.formTrigger", Name: "Form Trigger", Category: "trigger", Icon: "FileText", Description: "Start a workflow when a form is submitted", Outputs: []string{"main"}, Properties: properties}
}
func (*FormTrigger) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil || len(execution.TriggerData) == 0 {
		return nil, fmt.Errorf("Submit this form to start the workflow")
	}
	return [][]model.Item{execution.TriggerData}, nil
}
