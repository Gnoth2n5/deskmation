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
