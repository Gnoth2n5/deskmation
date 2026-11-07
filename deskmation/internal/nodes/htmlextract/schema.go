package htmlextract

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node HTML Extract
var Properties = []model.PropertyDefinition{
	{
		Name:        "source",
		DisplayName: "Source HTML",
		Type:        "textarea",
		Default:     "{{ $json.data }}",
		Placeholder: "<html>...</html>",
		Description: "HTML text or an expression that returns HTML",
		Required:    true,
	},
	{
		Name:        "cssSelector",
		DisplayName: "CSS Selector",
		Type:        "string",
		Default:     "h1",
		Placeholder: "h1.entry-title, a.link, table tr td",
		Description: "CSS selector for the content to extract",
		Required:    true,
	},
	{
		Name:        "attribute",
		DisplayName: "Attribute to Extract",
		Type:        "options",
		Default:     "text",
		Description: "Text, HTML, or an attribute to extract",
		Options: []model.PropertyOption{
			{Name: "Text Content", Value: "text"},
			{Name: "HTML Content", Value: "html"},
			{Name: "Link Target (href)", Value: "href"},
			{Name: "Image Source (src)", Value: "src"},
			{Name: "Title (title)", Value: "title"},
			{Name: "Class (class)", Value: "class"},
		},
	},
	{
		Name:        "key",
		DisplayName: "Output Key Name",
		Type:        "string",
		Default:     "result",
		Placeholder: "title",
		Description: "Output field for extracted content",
	},
	{
		Name:        "returnAll",
		DisplayName: "Return All Matches",
		Type:        "boolean",
		Default:     false,
		Description: "Return every matching element as an array",
	},
}

func init() {
	children := append([]model.PropertyDefinition(nil), Properties[1:]...)
	Properties = []model.PropertyDefinition{Properties[0], {Name: "extractionValues", DisplayName: "Extraction rules", Type: "collection", Properties: children}}
}

func init() {
	Properties[0].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"expression"}}}
	for i := range Properties[1].Properties {
		if Properties[1].Properties[i].Name == "attribute" {
			Properties[1].Properties[i].Options = append(Properties[1].Properties[i].Options, model.PropertyOption{Name: "Custom attribute", Value: "custom"})
		}
	}
	Properties[1].Properties = append(Properties[1].Properties, model.PropertyDefinition{Name: "customAttribute", DisplayName: "Attribute name", Type: "string", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"attribute": {"custom"}}}})
	Properties = append(Properties,
		model.PropertyDefinition{Name: "sourceMode", DisplayName: "Input source", Type: "options", Default: "expression", Options: []model.PropertyOption{{Name: "HTML expression", Value: "expression"}, {Name: "JSON field", Value: "json"}, {Name: "Binary file", Value: "binary"}}},
		model.PropertyDefinition{Name: "dataProperty", DisplayName: "HTML field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"json"}}}},
		model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"binary"}}}},
		model.PropertyDefinition{Name: "trimValues", DisplayName: "Trim whitespace", Type: "boolean", Default: true},
		model.PropertyDefinition{Name: "missingMatch", DisplayName: "When no elements match", Type: "options", Default: "empty", Options: []model.PropertyOption{{Name: "Return empty values", Value: "empty"}, {Name: "Stop with an error", Value: "error"}}},
	)
}
