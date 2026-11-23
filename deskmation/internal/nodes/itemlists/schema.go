package itemlists

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Item Lists
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "splitOutItems",
		Description: "Operation to perform",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Split Out Items (Array -> Items)", Value: "splitOutItems"},
			{Name: "Concatenate Items (Items -> Single Array)", Value: "concatenateItems"},
			{Name: "Sort Items", Value: "sort"},
			{Name: "Limit Items", Value: "limit"},
			{Name: "Remove Duplicates", Value: "removeDuplicates"},
		},
	},
	{
		Name:        "fieldToSplitOut",
		DisplayName: "Field to Split Out",
		Type:        "string",
		Default:     "items",
		Placeholder: "items",
		Description: "Path of the array to split into items",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"splitOutItems"},
			},
		},
	},
	{
		Name:        "destinationField",
		DisplayName: "Destination Field",
		Type:        "string",
		Default:     "data",
		Placeholder: "data",
		Description: "Field for the aggregated list",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"concatenateItems"},
			},
		},
	},
	{
		Name:        "sortField",
		DisplayName: "Sort Field",
		Type:        "string",
		Default:     "id",
		Placeholder: "id",
		Description: "Field to sort by",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"sort"},
			},
		},
	},
	{
		Name:        "sortOrder",
		DisplayName: "Sort Order",
		Type:        "options",
		Default:     "asc",
		Description: "Ascending or descending order",
		Options: []model.PropertyOption{
			{Name: "Ascending (A-Z, 0-9)", Value: "asc"},
			{Name: "Descending (Z-A, 9-0)", Value: "desc"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"sort"},
			},
		},
	},
	{
		Name:        "sortType",
		DisplayName: "Sort Type",
		Type:        "options",
		Default:     "auto",
		Description: "Compare numbers, strings, or detect the type",
		Options: []model.PropertyOption{
			{Name: "Auto Detect", Value: "auto"},
			{Name: "Number", Value: "number"},
			{Name: "String", Value: "string"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"sort"},
			},
		},
	},
	{
		Name:        "maxItems",
		DisplayName: "Max Items",
		Type:        "number",
		Default:     10,
		Description: "Maximum number of items to keep",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"limit"},
			},
		},
	},
	{
		Name:        "keep",
		DisplayName: "Keep",
		Type:        "options",
		Default:     "first",
		Description: "Keep the first or last items",
		Options: []model.PropertyOption{
			{Name: "First Items", Value: "first"},
			{Name: "Last Items", Value: "last"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"limit"},
			},
		},
	},
	{
		Name:        "compareField",
		DisplayName: "Compare Field",
		Type:        "string",
		Default:     "",
		Placeholder: "id",
		Description: "Field used to identify duplicate items. Leave empty to compare the whole JSON object.",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"removeDuplicates"},
			},
		},
	},
}

func init() {
	Properties[0].Options = append(Properties[0].Options, model.PropertyOption{Name: "Summarize", Value: "summarize"})
	Properties = append(Properties,
		model.PropertyDefinition{Name: "keepOtherFields", DisplayName: "Keep other fields when splitting", Type: "boolean", Default: false, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"splitOutItems"}}}},
		model.PropertyDefinition{Name: "aggregateFields", DisplayName: "Fields to aggregate", Type: "string", Description: "Comma-separated paths. Leave empty to aggregate all fields.", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"concatenateItems"}}}},
		model.PropertyDefinition{Name: "sortFields", DisplayName: "Sort fields", Type: "collection", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"sort"}}}, Properties: []model.PropertyDefinition{{Name: "field", DisplayName: "Field", Type: "string", Required: true}, {Name: "order", DisplayName: "Order", Type: "options", Default: "asc", Options: []model.PropertyOption{{Name: "Ascending", Value: "asc"}, {Name: "Descending", Value: "desc"}}}}},
		model.PropertyDefinition{Name: "summaryField", DisplayName: "Field to summarize", Type: "string", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"summarize"}}}},
		model.PropertyDefinition{Name: "aggregation", DisplayName: "Aggregation", Type: "options", Default: "count", Options: []model.PropertyOption{{Name: "Count", Value: "count"}, {Name: "Sum", Value: "sum"}}, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"summarize"}}}},
	)
}

func init() {
	for i := range Properties {
		if Properties[i].Name == "summaryField" {
			Properties[i].DisplayOptions.Show["aggregation"] = []interface{}{"sum"}
		}
	}
}
