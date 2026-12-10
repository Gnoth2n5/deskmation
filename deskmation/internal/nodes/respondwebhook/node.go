package respondwebhook

import (
	"context"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
)

func init() { node.Register(&RespondNode{}) }

type RespondNode struct{}

func (*RespondNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.respondToWebhook", Name: "Respond to Webhook", Category: "action", Icon: "Send", Description: "Send a response from the workflow branch", Outputs: []string{"main"}, Properties: []model.PropertyDefinition{
		{Name: "responseType", DisplayName: "Response type", Type: "options", Default: "json", Options: []model.PropertyOption{{Name: "JSON", Value: "json"}, {Name: "Text", Value: "text"}, {Name: "Binary", Value: "binary"}}},
		{Name: "responseCode", DisplayName: "Status code", Type: "number", Default: 200}, {Name: "responseBody", DisplayName: "Response body", Type: "json", Default: "{}", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"responseType": {"json"}}}}, {Name: "responseText", DisplayName: "Response text", Type: "textarea", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"responseType": {"text"}}}}, {Name: "responseHeaders", DisplayName: "Response headers", Type: "json", Default: "{}"}, {Name: "binaryProperty", DisplayName: "Binary property", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"responseType": {"binary"}}}},
	}}
}
func (*RespondNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil || execution.Respond == nil {
		return nil, fmt.Errorf("Run this node from a webhook with node response mode")
	}
	item := model.Item{}
	if len(input) > 0 {
		item = input[0]
	}
	mode, _ := current.Parameters["responseType"].(string)
	reply := model.WebhookReply{Mode: mode, Status: node.ToInt(current.Parameters["responseCode"], 200), Headers: map[string]string{}}
	headers, err := node.ResolveJSON(current.Parameters["responseHeaders"], item, input, execution)
	if err != nil {
		return nil, err
	}
	if values, ok := headers.(map[string]interface{}); ok {
		for key, value := range values {
			reply.Headers[key] = fmt.Sprint(value)
		}
	} else {
		return nil, fmt.Errorf("Response headers must contain an object")
	}
	if mode == "text" {
		reply.Body, err = expr.EvaluateValue(current.Parameters["responseText"], item, input, execution)
	} else if mode == "binary" {
		field, _ := current.Parameters["binaryProperty"].(string)
		reply.Binary = item.Binary[field]
	} else {
		reply.Body, err = node.ResolveJSON(current.Parameters["responseBody"], item, input, execution)
	}
	if err != nil {
		return nil, err
	}
	if err := execution.Respond(reply); err != nil {
		return nil, err
	}
	return [][]model.Item{input}, nil
}
