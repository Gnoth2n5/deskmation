package nodes

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"deskmation/internal/model"
)

type FileSystemNode struct{}

func init() {
	DefaultRegistry().Register(&FileSystemNode{})
}

func (n *FileSystemNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.fileSystem",
		Name:        "File System",
		Category:    "action",
		Description: "Đọc, ghi hoặc nối tiếp (append) tệp tin trên máy tính cục bộ",
		Icon:        "file-text",
		Outputs:     []string{"main"},
	}
}

func (n *FileSystemNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	op, _ := node.Parameters["operation"].(string)
	if op == "" {
		op = "read"
	}

	targetPath, _ := node.Parameters["path"].(string)
	if targetPath == "" {
		return nil, fmt.Errorf("đường dẫn tệp tin (path) không được để trống")
	}

	content, _ := node.Parameters["content"].(string)

	outputItems := make([]model.Item, 0)

	switch op {
	case "read":
		data, err := os.ReadFile(targetPath)
		if err != nil {
			return nil, fmt.Errorf("lỗi đọc tệp %s: %w", targetPath, err)
		}
		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"path":      targetPath,
				"content":   string(data),
				"sizeBytes": len(data),
			},
		})

	case "write":
		// Tạo thư mục cha nếu chưa tồn tại
		dir := filepath.Dir(targetPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("không thể tạo thư mục %s: %w", dir, err)
			}
		}

		if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
			return nil, fmt.Errorf("lỗi ghi tệp %s: %w", targetPath, err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"path":      targetPath,
				"success":   true,
				"operation": "write",
				"sizeBytes": len(content),
			},
		})

	case "append":
		dir := filepath.Dir(targetPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("không thể tạo thư mục %s: %w", dir, err)
			}
		}

		f, err := os.OpenFile(targetPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("không thể mở tệp %s để append: %w", targetPath, err)
		}
		defer f.Close()

		if _, err := f.WriteString(content + "\n"); err != nil {
			return nil, fmt.Errorf("lỗi ghi nối tiếp vào tệp %s: %w", targetPath, err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"path":      targetPath,
				"success":   true,
				"operation": "append",
			},
		})

	default:
		return nil, fmt.Errorf("thao tác tệp '%s' không được hỗ trợ", op)
	}

	return [][]model.Item{outputItems}, nil
}
