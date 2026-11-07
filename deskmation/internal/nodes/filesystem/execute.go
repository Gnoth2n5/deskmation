package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func copyFile(src, dst string) (int64, error) {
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

	dstFile, err := os.Create(dst)
	if err != nil {
		return 0, fmt.Errorf("Filesystem operation failed: %s %w", dst, err)
	}
	written, copyErr := io.Copy(dstFile, srcFile)
	closeErr := dstFile.Close()
	if copyErr != nil {
		return written, copyErr
	}
	return written, closeErr
}

// Execute thực hiện các thao tác tệp tin Text, Binary và Thư mục
func (n *FileSystemNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	operation, _ := node.Parameters["operation"].(string)
	filePath, _ := node.Parameters["filePath"].(string)
	destPath, _ := node.Parameters["destinationPath"].(string)
	content, _ := node.Parameters["content"].(string)

	filePath, _ = expr.EvaluateString(filePath, currentItem, inputItems, execCtx)
	destPath, _ = expr.EvaluateString(destPath, currentItem, inputItems, execCtx)
	content, _ = expr.EvaluateString(content, currentItem, inputItems, execCtx)

	if filePath == "" {
		return nil, fmt.Errorf("filePath is required")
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

		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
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
		binData, ok := currentItem.Binary["data"]
		if !ok || binData.FilePath == "" {
			return nil, fmt.Errorf("Input has no binary.data file to write")
		}

		written, err := copyFile(binData.FilePath, filePath)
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

		written, err := copyFile(filePath, destPath)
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
