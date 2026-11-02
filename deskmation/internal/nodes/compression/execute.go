package compression

import (
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// Execute thực hiện nén và giải nén theo operation
func (n *CompressionNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	operation, _ := node.Parameters["operation"].(string)
	rawSource, _ := node.Parameters["sourcePath"].(string)
	rawDest, _ := node.Parameters["destinationPath"].(string)

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		sourcePath, _ := expr.EvaluateString(rawSource, item, itemsToProcess, execCtx)
		destPath, _ := expr.EvaluateString(rawDest, item, itemsToProcess, execCtx)
		sourcePath = strings.TrimSpace(sourcePath)
		destPath = strings.TrimSpace(destPath)

		if sourcePath == "" {
			return nil, fmt.Errorf("đường dẫn nguồn (sourcePath) không được để trống")
		}
		if destPath == "" {
			return nil, fmt.Errorf("đường dẫn đích (destinationPath) không được để trống")
		}

		var filesCount int
		var totalSize int64
		var err error

		switch operation {
		case "zip":
			filesCount, totalSize, err = zipPath(sourcePath, destPath)
		case "unzip":
			filesCount, totalSize, err = unzipArchive(sourcePath, destPath)
		case "gzip":
			totalSize, err = gzipFile(sourcePath, destPath)
			filesCount = 1
		case "gunzip":
			totalSize, err = gunzipFile(sourcePath, destPath)
			filesCount = 1
		default:
			return nil, fmt.Errorf("thao tác '%s' không được hỗ trợ (chỉ hỗ trợ: zip, unzip, gzip, gunzip)", operation)
		}

		if err != nil {
			return nil, err
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"success":         true,
				"operation":       operation,
				"sourcePath":      sourcePath,
				"destinationPath": destPath,
				"size":            totalSize,
				"filesCount":      filesCount,
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}

func zipPath(source, dest string) (int, int64, error) {
	srcInfo, err := os.Stat(source)
	if err != nil {
		return 0, 0, fmt.Errorf("không thể truy cập nguồn '%s': %w", source, err)
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return 0, 0, fmt.Errorf("không thể tạo thư mục đích: %w", err)
	}

	zipFile, err := os.Create(dest)
	if err != nil {
		return 0, 0, fmt.Errorf("không thể tạo file zip '%s': %w", dest, err)
	}
	defer zipFile.Close()

	w := zip.NewWriter(zipFile)
	defer w.Close()

	count := 0

	if !srcInfo.IsDir() {
		header, err := zip.FileInfoHeader(srcInfo)
		if err != nil {
			return 0, 0, err
		}
		header.Name = filepath.Base(source)
		header.Method = zip.Deflate

		writer, err := w.CreateHeader(header)
		if err != nil {
			return 0, 0, err
		}

		file, err := os.Open(source)
		if err != nil {
			return 0, 0, err
		}
		defer file.Close()

		if _, err := io.Copy(writer, file); err != nil {
			return 0, 0, err
		}
		count = 1
	} else {
		err = filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			relPath, err := filepath.Rel(source, path)
			if err != nil {
				return err
			}
			if relPath == "." {
				return nil
			}

			header, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}
			header.Name = filepath.ToSlash(relPath)
			if info.IsDir() {
				header.Name += "/"
			} else {
				header.Method = zip.Deflate
			}

			writer, err := w.CreateHeader(header)
			if err != nil {
				return err
			}

			if !info.IsDir() {
				file, err := os.Open(path)
				if err != nil {
					return err
				}
				defer file.Close()
				if _, err := io.Copy(writer, file); err != nil {
					return err
				}
				count++
			}
			return nil
		})
		if err != nil {
			return 0, 0, fmt.Errorf("lỗi khi nén thư mục: %w", err)
		}
	}

	if err := w.Close(); err != nil {
		return 0, 0, err
	}

	destInfo, err := os.Stat(dest)
	if err != nil {
		return count, 0, nil
	}
	return count, destInfo.Size(), nil
}

func unzipArchive(source, dest string) (int, int64, error) {
	r, err := zip.OpenReader(source)
	if err != nil {
		return 0, 0, fmt.Errorf("không thể mở file zip '%s': %w", source, err)
	}
	defer r.Close()

	cleanDest := filepath.Clean(dest)
	if err := os.MkdirAll(cleanDest, 0755); err != nil {
		return 0, 0, fmt.Errorf("không thể tạo thư mục giải nén: %w", err)
	}

	count := 0
	var totalSize int64

	for _, f := range r.File {
		targetPath := filepath.Join(cleanDest, f.Name)
		if !strings.HasPrefix(filepath.Clean(targetPath), cleanDest+string(os.PathSeparator)) && filepath.Clean(targetPath) != cleanDest {
			return 0, 0, fmt.Errorf("đường dẫn file zip không an toàn (Zip Slip): %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(targetPath, 0755)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return 0, 0, err
		}

		outFile, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return 0, 0, fmt.Errorf("không thể tạo file '%s': %w", targetPath, err)
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return 0, 0, err
		}

		written, err := io.Copy(outFile, rc)
		rc.Close()
		outFile.Close()
		if err != nil {
			return 0, 0, fmt.Errorf("không thể ghi file '%s': %w", targetPath, err)
		}

		count++
		totalSize += written
	}

	return count, totalSize, nil
}

func gzipFile(source, dest string) (int64, error) {
	srcFile, err := os.Open(source)
	if err != nil {
		return 0, fmt.Errorf("không thể mở nguồn '%s': %w", source, err)
	}
	defer srcFile.Close()

	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return 0, fmt.Errorf("không thể tạo thư mục đích: %w", err)
	}

	dstFile, err := os.Create(dest)
	if err != nil {
		return 0, fmt.Errorf("không thể tạo đích '%s': %w", dest, err)
	}
	defer dstFile.Close()

	gw := gzip.NewWriter(dstFile)
	defer gw.Close()

	if _, err := io.Copy(gw, srcFile); err != nil {
		return 0, fmt.Errorf("lỗi gzip: %w", err)
	}

	if err := gw.Close(); err != nil {
		return 0, err
	}

	info, err := os.Stat(dest)
	if err != nil {
		return 0, nil
	}
	return info.Size(), nil
}

func gunzipFile(source, dest string) (int64, error) {
	srcFile, err := os.Open(source)
	if err != nil {
		return 0, fmt.Errorf("không thể mở nguồn '%s': %w", source, err)
	}
	defer srcFile.Close()

	gr, err := gzip.NewReader(srcFile)
	if err != nil {
		return 0, fmt.Errorf("không thể đọc định dạng gzip từ '%s': %w", source, err)
	}
	defer gr.Close()

	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return 0, fmt.Errorf("không thể tạo thư mục đích: %w", err)
	}

	dstFile, err := os.Create(dest)
	if err != nil {
		return 0, fmt.Errorf("không thể tạo đích '%s': %w", dest, err)
	}
	defer dstFile.Close()

	written, err := io.Copy(dstFile, gr)
	if err != nil {
		return 0, fmt.Errorf("lỗi gunzip: %w", err)
	}
	return written, nil
}

