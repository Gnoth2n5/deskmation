package stopanderror

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Stop and Error
var Properties = []model.PropertyDefinition{
	{
		Name:        "errorMessage",
		DisplayName: "Error Message",
		Type:        "textarea",
		Default:     "Workflow stopped with an error",
		Placeholder: "Order #{{ $json.orderId }} is not valid",
		Description: "Error message that stops this execution. Expressions are supported.",
		Required:    true,
	},
}

func init() {
	Properties[0].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"errorType": {"message"}}}
	Properties = append(Properties, model.PropertyDefinition{Name: "errorType", DisplayName: "Error type", Type: "options", Default: "message", Options: []model.PropertyOption{{Name: "Message", Value: "message"}, {Name: "Error object", Value: "object"}}}, model.PropertyDefinition{Name: "errorObject", DisplayName: "Error object", Type: "json", Default: "{\"message\":\"Workflow stopped\"}", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"errorType": {"object"}}}})
}
