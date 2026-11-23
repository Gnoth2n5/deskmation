package filesystem

import (
	"context"
	"deskmation/internal/node"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func copyFile(ctx context.Context, src, dst string) (int64, error) {
	srcFile, err := os.Open(src)
	if err != nil {
		return 0, fmt.Errorf("Filesystem operation failed: %s %w", src, err)
	}
	defer srcFile.Close()
	sourceInfo, err := srcFile.Stat()
	if err != nil {
		return 0, err
	}
	if destinationInfo, err := os.Stat(dst); err == nil && os.SameFile(sourceInfo, destinationInfo) {
		return sourceInfo.Size(), nil
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return 0, fmt.Errorf("Filesystem operation failed: %w", err)
	}

	var written int64
	err = node.WriteFile(ctx, dst, sourceInfo.Mode().Perm(), func(writer io.Writer) error {
		var copyErr error
		written, copyErr = node.CopyContext(ctx, writer, srcFile)
		return copyErr
	})
	return written, err
}

// Execute thực hiện các thao tác tệp tin Text, Binary và Thư mục
func (n *FileSystemNode) executeOne(ctx context.Context, execCtx *model.ExecutionContext, current *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	operation, _ := current.Parameters["operation"].(string)
	filePath, _ := current.Parameters["filePath"].(string)
	destPath, _ := current.Parameters["destinationPath"].(string)
	content, _ := current.Parameters["content"].(string)

	var err error
	filePath, err = expr.EvaluateString(filePath, currentItem, inputItems, execCtx)
	if err != nil {
		return nil, err
	}
	if operation == "copy" {
		destPath, err = expr.EvaluateString(destPath, currentItem, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
	}
	if operation == "write" || operation == "append" {
		content, err = expr.EvaluateString(content, currentItem, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
	}

	if filePath == "" {
		return nil, fmt.Errorf("filePath is required")
	}

	binaryProperty, _ := current.Parameters["binaryProperty"].(string)
	if binaryProperty == "" {
		binaryProperty = "data"
	}
	var outputItems []model.Item

	switch operation {
	case "read":
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", filePath, err)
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

	case "readBinary":
		fi, err := os.Stat(filePath)
		if err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", filePath, err)
		}
		if fi.IsDir() {
			return nil, fmt.Errorf("Path '%s' is a folder, not a file", filePath)
		}

		mimeType := mime.TypeByExtension(filepath.Ext(filePath))
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		fileName := filepath.Base(filePath)
		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"fileName": fileName,
				"mimeType": mimeType,
				"fileSize": fi.Size(),
				"filePath": filePath,
			},
			Binary: map[string]model.BinaryData{
				"data": {
					FileName: fileName,
					MimeType: mimeType,
					FilePath: filePath,
					FileSize: fi.Size(),
				},
			},
		})

	case "write":
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", dir, err)
		}

		if err := node.WriteFile(ctx, filePath, 0644, func(writer io.Writer) error {
			_, err := node.CopyContext(ctx, writer, strings.NewReader(content))
			return err
		}); err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", filePath, err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"filePath": filePath,
				"success":  true,
				"action":   "write",
				"size":     len(content),
			},
		})

	case "writeBinary":
		binData, ok := currentItem.Binary[binaryProperty]
		if !ok || binData.FilePath == "" {
			return nil, fmt.Errorf("Input has no binary.data file to write")
		}

		written, err := copyFile(ctx, binData.FilePath, filePath)
		if err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %w", err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"filePath": filePath,
				"fileName": filepath.Base(filePath),
				"size":     written,
				"success":  true,
				"action":   "writeBinary",
			},
		})

	case "append":
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", dir, err)
		}

		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", filePath, err)
		}
		defer f.Close()

		if _, err := f.WriteString(content); err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", filePath, err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"filePath": filePath,
				"success":  true,
				"action":   "append",
			},
		})

	case "list":
		entries, err := os.ReadDir(filePath)
		if err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", filePath, err)
		}

		for _, entry := range entries {
			info, _ := entry.Info()
			size := int64(0)
			if info != nil {
				size = info.Size()
			}
			outputItems = append(outputItems, model.Item{
				JSON: map[string]interface{}{
					"name":  entry.Name(),
					"path":  filepath.Join(filePath, entry.Name()),
					"isDir": entry.IsDir(),
					"size":  size,
				},
			})
		}

	case "copy":
		if destPath == "" {
			return nil, fmt.Errorf("destinationPath is required")
		}

		written, err := copyFile(ctx, filePath, destPath)
		if err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %w", err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"source":      filePath,
				"destination": destPath,
				"size":        written,
				"success":     true,
			},
		})

	case "delete":
		if err := os.RemoveAll(filePath); err != nil {
			return nil, fmt.Errorf("Filesystem operation failed: %s %w", filePath, err)
		}
		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"path":    filePath,
				"deleted": true,
				"success": true,
			},
		})

	default:
		return nil, fmt.Errorf("Operation '%s' is not supported", operation)
	}

	return [][]model.Item{outputItems}, nil
}

func (n *FileSystemNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	mode, _ := current.Parameters["executeMode"].(string)
	if mode != "eachItem" || len(input) < 2 {
		return n.executeOne(ctx, execCtx, current, input)
	}
	output := []model.Item{}
	for _, item := range input {
		if err := ctx.Err(); err != nil {
			return [][]model.Item{output}, err
		}
		result, err := n.executeOne(ctx, execCtx, current, []model.Item{item})
		if err != nil {
			return [][]model.Item{output}, err
		}
		if len(result) > 0 {
			output = append(output, result[0]...)
		}
	}
	return [][]model.Item{output}, nil
}
