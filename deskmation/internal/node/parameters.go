package node

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func parameterVisible(property model.PropertyDefinition, values map[string]interface{}) bool {
	visible := true
	if property.DisplayOptions != nil {
		for key, expected := range property.DisplayOptions.Show {
			matched := false
			for _, value := range expected {
				matched = matched || fmt.Sprint(values[key]) == fmt.Sprint(value)
			}
			visible = visible && matched
		}
		for key, expected := range property.DisplayOptions.Hide {
			for _, value := range expected {
				if fmt.Sprint(values[key]) == fmt.Sprint(value) {
					visible = false
				}
			}
		}
	}

	return visible
}

func PrepareParameters(properties []model.PropertyDefinition, saved map[string]interface{}, hasCredential bool) (map[string]interface{}, error) {
	values := make(map[string]interface{}, len(saved)+len(properties))
	for key, value := range saved {
		values[key] = value
	}
	for _, property := range properties {
		if _, exists := values[property.Name]; exists {
			continue
		}
		if property.Type == "collection" && property.Name != "attachments" {
			legacy := map[string]interface{}{}
			for _, child := range property.Properties {
				if value, exists := saved[child.Name]; exists {
					legacy[child.Name] = value
				}
			}
			if len(legacy) > 0 {
				values[property.Name] = []interface{}{legacy}
			}
		} else if property.Default != nil {
			values[property.Name] = property.Default
		}
	}
	for _, property := range properties {
		if !parameterVisible(property, values) {
			continue
		}
		value := values[property.Name]
		if text, ok := value.(string); ok {
			if property.Type == "boolean" && (text == "true" || text == "false") {
				value = text == "true"
				values[property.Name] = value
			}
			if property.Type == "number" {
				if number, err := strconv.ParseFloat(text, 64); err == nil {
					value = number
					values[property.Name] = value
				}
			}
		}
		credentialField := false
		if hasCredential {
			switch property.Name {
			case "host", "port", "database", "databasePath", "user", "password", "botToken", "webhookUrl":
				credentialField = true
			}
		}
		if property.Required && (value == nil || value == "") && !credentialField {
			return nil, fmt.Errorf("%s is required", property.DisplayName)
		}
		if property.Type == "number" && value != nil && value != "" {
			if text, ok := value.(string); ok && strings.Contains(text, "{{") {
				continue
			}
			number, err := strconv.ParseFloat(fmt.Sprint(value), 64)
			if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || (property.Min != nil && number < *property.Min) || (property.Max != nil && number > *property.Max) {
				return nil, fmt.Errorf("%s is outside the allowed range", property.DisplayName)
			}
		}
		if property.Type == "json" {
			if text, ok := value.(string); ok && text != "" && !strings.Contains(text, "{{") && !json.Valid([]byte(text)) {
				return nil, fmt.Errorf("%s must contain valid JSON", property.DisplayName)
			}
		}
		if property.Type == "collection" && value != nil {
			rows, ok := value.([]interface{})
			if !ok {
				return nil, fmt.Errorf("%s must contain rows", property.DisplayName)
			}
			normalizedRows := make([]interface{}, len(rows))
			for i, raw := range rows {
				row, ok := raw.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("%s contains an invalid row", property.DisplayName)
				}
				normalized, err := PrepareParameters(property.Properties, row, false)
				if err != nil {
					return nil, err
				}
				normalizedRows[i] = normalized
			}
			values[property.Name] = normalizedRows
		}
	}
	return values, nil
}

func ResolveJSON(value interface{}, item model.Item, all []model.Item, ctx *model.ExecutionContext) (interface{}, error) {
	if text, ok := value.(string); ok {
		if strings.HasPrefix(strings.TrimSpace(text), "{{") || strings.HasPrefix(strings.TrimSpace(text), "={{") {
			return expr.EvaluateValue(text, item, all, ctx)
		}
		if text == "" {
			return nil, nil
		}
		if err := json.Unmarshal([]byte(text), &value); err != nil {
			return nil, fmt.Errorf("Data must contain valid JSON: %w", err)
		}
	}
	return expr.EvaluateValue(value, item, all, ctx)
}

// ResolveTypedParameters evaluates node options with the first input item.
func ResolveTypedParameters(properties []model.PropertyDefinition, values map[string]interface{}, input []model.Item, ctx *model.ExecutionContext, credential bool) (map[string]interface{}, error) {
	item := model.Item{}
	if len(input) > 0 {
		item = input[0]
	}
	for _, property := range properties {
		if property.Type == "options" && parameterVisible(property, values) {
			if text, ok := values[property.Name].(string); ok && strings.Contains(text, "{{") {
				resolved, err := expr.EvaluateValue(text, item, input, ctx)
				if err != nil {
					return nil, err
				}
				values[property.Name] = resolved
			}
		}
	}
	for _, property := range properties {
		if !parameterVisible(property, values) {
			continue
		}

		value := values[property.Name]
		if property.Type == "number" || property.Type == "boolean" || property.Type == "options" || property.Type == "workflow" {
			if text, ok := value.(string); ok && strings.Contains(text, "{{") {
				resolved, err := expr.EvaluateValue(text, item, input, ctx)
				if err != nil {
					return nil, err
				}
				values[property.Name] = resolved
				if property.Type == "number" {
					number, parseErr := strconv.ParseFloat(fmt.Sprint(resolved), 64)
					if parseErr != nil {
						return nil, fmt.Errorf("%s must evaluate to a number", property.DisplayName)
					}
					values[property.Name] = number
				}
				if property.Type == "boolean" {
					if _, ok := resolved.(bool); !ok {
						return nil, fmt.Errorf("%s must evaluate to a boolean", property.DisplayName)
					}
				}
			}
		}
	}
	return PrepareParameters(properties, values, credential)
}
