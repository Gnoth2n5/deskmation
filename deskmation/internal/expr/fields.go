package expr

import (
	"fmt"
	"strings"
)

func SetField(data map[string]interface{}, path string, value interface{}) error {
	parts := strings.Split(path, ".")
	for _, part := range parts[:len(parts)-1] {
		next, exists := data[part]
		if !exists {
			next = map[string]interface{}{}
			data[part] = next
		}
		object, ok := next.(map[string]interface{})
		if !ok {
			return fmt.Errorf("Field %q has a non-object parent", path)
		}
		data = object
	}
	if parts[len(parts)-1] == "" {
		return fmt.Errorf("Field name is required")
	}
	data[parts[len(parts)-1]] = value
	return nil
}

func DeleteField(data map[string]interface{}, path string) {
	parts := strings.Split(path, ".")
	for _, part := range parts[:len(parts)-1] {
		next, ok := data[part].(map[string]interface{})
		if !ok {
			return
		}
		data = next
	}
	delete(data, parts[len(parts)-1])
}
