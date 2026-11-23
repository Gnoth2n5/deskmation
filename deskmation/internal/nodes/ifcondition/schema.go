package ifcondition

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node If Condition
var Properties = []model.PropertyDefinition{
	{
		Name:        "combinator",
		DisplayName: "Combine Conditions",
		Type:        "options",
		Default:     "and",
		Description: "Require all conditions (AND) or at least one condition (OR)",
		Options: []model.PropertyOption{
			{Name: "AND (All Conditions Must Match)", Value: "and"},
			{Name: "OR (Any Condition Matches)", Value: "or"},
		},
	},
	{
		Name:        "field",
		DisplayName: "Field Path",
		Type:        "string",
		Default:     "statusCode",
		Placeholder: "data.status",
		Description: "JSON field path to compare",
		Required:    true,
	},
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "equals",
		Description: "Comparison operation",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Equals (==)", Value: "equals"},
			{Name: "Not Equals (!=)", Value: "notEquals"},
			{Name: "Contains", Value: "contains"},
			{Name: "Not Contains", Value: "notContains"},
			{Name: "Matches Regex", Value: "regex"},
			{Name: "Does Not Match Regex", Value: "notRegex"},
			{Name: "Greater Than (>)", Value: "greaterThan"},
			{Name: "Less Than (<)", Value: "lessThan"},
			{Name: "Date Is Before", Value: "isBefore"},
			{Name: "Date Is After", Value: "isAfter"},
			{Name: "Array Contains", Value: "arrayContains"},
			{Name: "Is Empty", Value: "isEmpty"},
			{Name: "Is Not Empty", Value: "isNotEmpty"},
		},
	},
	{
		Name:        "value",
		DisplayName: "Compare Value",
		Type:        "string",
		Default:     "200",
		Placeholder: "{{ $json.value }}",
		Description: "Value to compare or transform. Expressions are supported.",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {
					"equals", "notEquals", "contains", "notContains",
					"regex", "notRegex", "greaterThan", "lessThan",
					"isBefore", "isAfter", "arrayContains",
				},
			},
		},
	},
}

func init() {
	children := append([]model.PropertyDefinition(nil), Properties[1:]...)
	children[1].Options = append(children[1].Options, model.PropertyOption{Name: "Greater than or equal", Value: "greaterOrEqual"}, model.PropertyOption{Name: "Less than or equal", Value: "lessOrEqual"}, model.PropertyOption{Name: "Exists", Value: "exists"}, model.PropertyOption{Name: "Does not exist", Value: "notExists"}, model.PropertyOption{Name: "Starts with", Value: "startsWith"}, model.PropertyOption{Name: "Ends with", Value: "endsWith"})
	children[2].DisplayOptions = nil
	children = append(children, model.PropertyDefinition{Name: "type", DisplayName: "Data type", Type: "options", Default: "auto", Options: []model.PropertyOption{{Name: "Auto", Value: "auto"}, {Name: "String", Value: "string"}, {Name: "Number", Value: "number"}, {Name: "Boolean", Value: "boolean"}, {Name: "Object", Value: "object"}, {Name: "Array", Value: "array"}}}, model.PropertyDefinition{Name: "ignoreCase", DisplayName: "Ignore case", Type: "boolean", Default: false})
	Properties = []model.PropertyDefinition{Properties[0], {Name: "conditions", DisplayName: "Conditions", Type: "collection", Properties: children}}
}

func init() {
	for i := range Properties[1].Properties {
		field := &Properties[1].Properties[i]
		switch field.Name {
		case "value", "type":
			field.DisplayOptions = &model.DisplayOptions{Hide: map[string][]interface{}{"operation": {"exists", "notExists", "isEmpty", "isNotEmpty"}}}
		case "ignoreCase":
			field.DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"equals", "notEquals", "contains", "notContains", "regex", "notRegex", "startsWith", "endsWith"}, "type": {"auto", "string"}}}
		}
	}
}
