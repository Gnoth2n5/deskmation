package emailsend

import (
	"fmt"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func resolveAttachments(current *model.Node, item model.Item, input []model.Item, execution *model.ExecutionContext) ([]model.BinaryData, error) {
	rows, exists := current.Parameters["attachments"]
	if !exists {
		legacy := []interface{}{}
		if path, _ := current.Parameters["attachmentPath"].(string); path != "" {
			legacy = append(legacy, map[string]interface{}{"source": "path", "filePath": path})
		}
		fields, _ := current.Parameters["binaryProperties"].(string)
		for _, field := range strings.Split(fields, ",") {
			if field = strings.TrimSpace(field); field != "" {
				legacy = append(legacy, map[string]interface{}{"source": "binary", "binaryProperty": field})
			}
		}
		rows = legacy
	}
	list, ok := rows.([]interface{})
	if !ok {
		return nil, fmt.Errorf("Attachments must contain rows. Select a source for each attachment.")
	}
	attachments := []model.BinaryData{}
	for _, raw := range list {
		row, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("An attachment is invalid. Select its source again.")
		}
		source, _ := row["source"].(string)
		if source == "path" {
			path, _ := row["filePath"].(string)
			path, err := expr.EvaluateString(path, item, input, execution)
			if err != nil {
				return nil, err
			}
			if path = strings.TrimSpace(path); path == "" {
				return nil, fmt.Errorf("Attachment path is empty. Select a file.")
			}
			attachments = append(attachments, model.BinaryData{FilePath: path})
		} else if source == "binary" {
			field, _ := row["binaryProperty"].(string)
			field, err := expr.EvaluateString(field, item, input, execution)
			if err != nil {
				return nil, err
			}
			file, exists := item.Binary[field]
			if !exists {
				return nil, fmt.Errorf("Input binary field %q is unavailable. Connect the attachment input.", field)
			}
			attachments = append(attachments, file)
		} else {
			return nil, fmt.Errorf("Attachment source is invalid. Select a file path or binary field.")
		}
	}
	return attachments, nil
}
