package trigger

import (
	"deskmation/internal/model"
	"fmt"
	"math"
	"net/mail"
	"strconv"
)

func validateForm(values map[string]interface{}, fields []model.FormField) error {
	for _, field := range fields {
		value := fmt.Sprint(values[field.Name])
		if values[field.Name] == nil {
			value = ""
		}
		if field.Required && value == "" {
			return fmt.Errorf("%s is required", field.Label)
		}
		switch field.Type {
		case "number":
			if value != "" {
				number, err := strconv.ParseFloat(value, 64)
				if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
					return fmt.Errorf("%s must contain a number", field.Label)
				}
				values[field.Name] = number
			}
		case "checkbox":
			values[field.Name] = value == "on" || value == "true"
			if field.Required && values[field.Name] != true {
				return fmt.Errorf("%s is required", field.Label)
			}
		case "email":
			if value != "" {
				address, err := mail.ParseAddress(value)
				if err != nil || address.Address != value {
					return fmt.Errorf("%s must contain an email address", field.Label)
				}
			}
		}
	}
	return nil
}
