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

	if evalPath, err := expr.EvaluateString(filePath, currentItem, inputItems, execCtx); err == nil && evalPath != "" {
		filePath = evalPath
	}
	if evalDest, err := expr.EvaluateString(destPath, currentItem, inputItems, execCtx); err == nil && evalDest != "" {
		destPath = evalDest
	}
	if evalContent, err := expr.EvaluateString(content, currentItem, inputItems, execCtx); err == nil {
		content = evalContent
	}

	if filePath == "" {
		return nil, fmt.Errorf("đường dẫn tệp/thư mục (filePath) không được để trống")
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

	case "readBinary":
		fi, err := os.Stat(filePath)
		if err != nil {
			return nil, fmt.Errorf("không thể truy cập tệp nhị phân '%s': %w", filePath, err)
		}
		if fi.IsDir() {
			return nil, fmt.Errorf("đường dẫn '%s' là thư mục, không phải tệp", filePath)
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

	case "writeBinary":
		binData, ok := currentItem.Binary["data"]
		if !ok || binData.FilePath == "" {
			return nil, fmt.Errorf("không tìm thấy dữ liệu nhị phân (binary.data) từ node trước để ghi ra đĩa")
		}

		srcFile, err := os.Open(binData.FilePath)
		if err != nil {
			return nil, fmt.Errorf("không thể mở file nguồn tạm '%s': %w", binData.FilePath, err)
		}
		defer srcFile.Close()

		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, fmt.Errorf("không thể tạo thư mục đích: %w", err)
		}

		dstFile, err := os.Create(filePath)
		if err != nil {
			return nil, fmt.Errorf("không thể tạo file đích '%s': %w", filePath, err)
		}
		defer dstFile.Close()

		written, err := io.Copy(dstFile, srcFile)
		if err != nil {
			return nil, fmt.Errorf("lỗi sao chép dữ liệu nhị phân: %w", err)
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

	case "list":
		entries, err := os.ReadDir(filePath)
		if err != nil {
			return nil, fmt.Errorf("không thể đọc thư mục '%s': %w", filePath, err)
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
			return nil, fmt.Errorf("đường dẫn đích (destinationPath) không được để trống khi sao chép")
		}

		srcFile, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("không thể mở file nguồn '%s': %w", filePath, err)
		}
		defer srcFile.Close()

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return nil, fmt.Errorf("không thể tạo thư mục đích: %w", err)
		}

		dstFile, err := os.Create(destPath)
		if err != nil {
			return nil, fmt.Errorf("không thể tạo file đích '%s': %w", destPath, err)
		}
		defer dstFile.Close()

		written, err := io.Copy(dstFile, srcFile)
		if err != nil {
			return nil, fmt.Errorf("lỗi sao chép file: %w", err)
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
			return nil, fmt.Errorf("không thể xóa '%s': %w", filePath, err)
		}
		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"path":    filePath,
				"deleted": true,
				"success": true,
			},
		})

	default:
		return nil, fmt.Errorf("thao tác '%s' không được hỗ trợ", operation)
	}

	return [][]model.Item{outputItems}, nil
}
