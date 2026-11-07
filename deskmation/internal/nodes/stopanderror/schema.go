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

