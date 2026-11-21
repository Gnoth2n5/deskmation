package wait

import (
	"deskmation/internal/model"
	"fmt"
	"regexp"
)

var fieldName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)

func FormFields(parameters map[string]interface{}) ([]model.FormField, error) {
	rows, ok := parameters["formFields"].([]interface{})
	if !ok || len(rows) == 0 || len(rows) > 50 {
		return nil, fmt.Errorf("Add from 1 to 50 form fields")
	}
	fields := make([]model.FormField, 0, len(rows))
	names := map[string]bool{}
	for _, raw := range rows {
		row, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("Form fields must contain rows")
		}
		name, _ := row["name"].(string)
		label, _ := row["label"].(string)
		kind, _ := row["type"].(string)
		required, _ := row["required"].(bool)
		if !fieldName.MatchString(name) || names[name] {
			return nil, fmt.Errorf("Use a unique form field name with letters, numbers, underscores, or hyphens")
		}
		names[name] = true
		if label == "" {
			label = name
		}
		if kind == "" {
			kind = "text"
		}
		switch kind {
		case "text", "number", "email", "checkbox":
		default:
			return nil, fmt.Errorf("Select a supported form field type")
		}
		fields = append(fields, model.FormField{Name: name, Label: label, Type: kind, Required: required})
	}
	return fields, nil
}
