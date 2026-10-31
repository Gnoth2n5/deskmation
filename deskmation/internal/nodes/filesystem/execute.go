package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// Execute thực hiện thao tác Đọc / Ghi / Thêm file
func (n *FileSystemNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	operation, _ := node.Parameters["operation"].(string)
	filePath, _ := node.Parameters["filePath"].(string)
	content, _ := node.Parameters["content"].(string)

	if evalPath, err := expr.EvaluateString(filePath, currentItem, inputItems, execCtx); err == nil && evalPath != "" {
		filePath = evalPath
	}
	if evalContent, err := expr.EvaluateString(content, currentItem, inputItems, execCtx); err == nil {
		content = evalContent
	}

	if filePath == "" {
		return nil, fmt.Errorf("đường dẫn file (filePath) không được để trống")
	}

	var outputItems []model.Item

	switch operation {
	case "read":
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("không thể đọc file '%s': %w", filePath, err)
		}

		var parsedJSON interface{}
		if err := json.Unmarshal(data, &parsedJSON); err == nil {
			outputItems = append(outputItems, model.Item{
				JSON: map[string]interface{}{
					"filePath": filePath,
					"data":     parsedJSON,
					"size":     len(data),
				},
			})
		} else {
			outputItems = append(outputItems, model.Item{
				JSON: map[string]interface{}{
					"filePath": filePath,
					"content":  string(data),
					"size":     len(data),
				},
			})
		}

	case "write":
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("không thể tạo thư mục '%s': %w", dir, err)
		}

		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			return nil, fmt.Errorf("không thể ghi file '%s': %w", filePath, err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"filePath": filePath,
				"success":  true,
				"action":   "write",
				"size":     len(content),
			},
		})

	case "append":
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("không thể tạo thư mục '%s': %w", dir, err)
		}

		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("không thể mở file để nối '%s': %w", filePath, err)
		}
		defer f.Close()

		if _, err := f.WriteString(content); err != nil {
			return nil, fmt.Errorf("lỗi ghi thêm vào file '%s': %w", filePath, err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"filePath": filePath,
				"success":  true,
				"action":   "append",
			},
		})

	default:
		return nil, fmt.Errorf("thao tác '%s' không được hỗ trợ", operation)
	}

	return [][]model.Item{outputItems}, nil
}
