package compression

import (
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	nodeutil "deskmation/internal/node"
)

const maxExtractedBytes = 512 << 20

func (n *CompressionNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if len(input) == 0 {
		input = []model.Item{{JSON: map[string]interface{}{}}}
	}
	output := []model.Item{}
	for _, item := range input {
		operation, _ := current.Parameters["operation"].(string)
		sourceMode, _ := current.Parameters["sourceMode"].(string)
		source, _ := current.Parameters["sourcePath"].(string)
		destination, _ := current.Parameters["destinationPath"].(string)
		var err error
		if sourceMode != "binary" {
			source, err = expr.EvaluateString(source, item, input, execCtx)
			if err != nil {
				return nil, err
			}
			destination, err = expr.EvaluateString(destination, item, input, execCtx)
			if err != nil {
				return nil, err
			}
		}
		if sourceMode == "binary" {
			field, _ := current.Parameters["binaryProperty"].(string)
			if field == "" {
				field = "data"
			}
			source = item.Binary[field].FilePath
			extension := ".zip"
			if operation == "gzip" {
				extension = ".gz"
			}
			if operation == "gunzip" {
				extension = ".bin"
			}
			destination = filepath.Join(model.GetBinaryTempDir(), fmt.Sprintf("compression_%d%s", time.Now().UnixNano(), extension))
			if operation == "unzip" {
				destination = strings.TrimSuffix(destination, extension)
			}
		}
		if source == "" || destination == "" {
			return nil, fmt.Errorf("Source and destination paths are required")
		}
		sourceInfo, err := os.Stat(source)
		if err != nil {
			return nil, err
		}
		if destinationInfo, err := os.Stat(destination); err == nil && os.SameFile(sourceInfo, destinationInfo) {
			return nil, fmt.Errorf("Source and destination must be different")
		}
		count := 1
		var size int64
		switch operation {
		case "zip":
			count, size, err = zipPath(ctx, source, destination)
		case "unzip":
			count, size, err = unzipArchive(ctx, source, destination)
		case "gzip":
			size, err = gzipFile(ctx, source, destination)
		case "gunzip":
			size, err = gunzipFile(ctx, source, destination)
		default:
			return nil, fmt.Errorf("Compression operation %q is not supported", operation)
		}
		if err != nil {
			return [][]model.Item{output}, err
		}
		if sourceMode == "binary" && operation != "unzip" {
			if err := model.TrackBinaryFile(destination); err != nil {
				return nil, err
			}
		}
		data := model.Item{JSON: map[string]interface{}{"success": true, "operation": operation, "sourcePath": source, "destinationPath": destination, "filesCount": count, "size": size}}
		if operation != "unzip" {
			data.Binary = fileBinary(destination, sourceMode == "binary")
			output = append(output, data)
		} else if sourceMode == "binary" {
			err = filepath.WalkDir(destination, func(path string, entry os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.IsDir() {
					return nil
				}
				if err := model.TrackBinaryFile(path); err != nil {
					return err
				}
				output = append(output, model.Item{JSON: map[string]interface{}{"filePath": path}, Binary: fileBinary(path, true)})
				return nil
			})
			if err != nil {
				return [][]model.Item{output}, err
			}
		} else {
			output = append(output, data)
		}
	}
	return [][]model.Item{output}, nil
}

func fileBinary(path string, temporary bool) map[string]model.BinaryData {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	return map[string]model.BinaryData{"data": {FileName: filepath.Base(path), FilePath: path, MimeType: mime.TypeByExtension(filepath.Ext(path)), FileSize: info.Size(), Temporary: temporary}}
}

func zipPath(ctx context.Context, source, destination string) (int, int64, error) {
	count := 0
	err := nodeutil.WriteFile(ctx, destination, 0644, func(writer io.Writer) error {
		archive := zip.NewWriter(writer)
		var temporaryInfo os.FileInfo
		if file, ok := writer.(*os.File); ok {
			temporaryInfo, _ = file.Stat()
		}
		sourceInfo, err := os.Stat(source)
		if err != nil {
			return err
		}
		base := filepath.Dir(source)
		if sourceInfo.IsDir() {
			base = source
		}
		err = filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			absolute, _ := filepath.Abs(path)
			target, _ := filepath.Abs(destination)
			if absolute == target || (temporaryInfo != nil && os.SameFile(info, temporaryInfo)) {
				return nil
			}
			if info.IsDir() && path == source {
				return nil
			}
			relative, err := filepath.Rel(base, path)
			if err != nil {
				return err
			}
			header, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}
			header.Name = filepath.ToSlash(relative)
			if info.IsDir() {
				header.Name += "/"
			}
			header.Method = zip.Deflate
			entry, err := archive.CreateHeader(header)
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			_, copyErr := nodeutil.CopyContext(ctx, entry, file)
			closeErr := file.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			count++
			return nil
		})
		closeErr := archive.Close()
		if err != nil {
			return err
		}
		return closeErr
	})
	if err != nil {
		return count, 0, err
	}
	info, err := os.Stat(destination)
	if err != nil {
		return count, 0, err
	}
	return count, info.Size(), nil
}

func unzipArchive(ctx context.Context, source, destination string) (int, int64, error) {
	archive, err := zip.OpenReader(source)
	if err != nil {
		return 0, 0, err
	}
	defer archive.Close()
	if len(archive.File) > 10000 {
		return 0, 0, fmt.Errorf("Archive contains too many entries")
	}
	if err := os.MkdirAll(destination, 0755); err != nil {
		return 0, 0, err
	}
	root, err := os.OpenRoot(destination)
	if err != nil {
		return 0, 0, err
	}
	defer root.Close()
	count := 0
	var total int64
	for _, entry := range archive.File {
		if err := ctx.Err(); err != nil {
			return count, total, err
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			return count, total, fmt.Errorf("Archive links are not supported")
		}
		name := filepath.FromSlash(entry.Name)
		if entry.FileInfo().IsDir() {
			if err := root.MkdirAll(name, 0755); err != nil {
				return count, total, err
			}
			continue
		}
		if entry.UncompressedSize64 > uint64(maxExtractedBytes-total) {
			return count, total, fmt.Errorf("Archive exceeds the 512 MiB extraction limit")
		}
		if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return count, total, err
		}
		temporary := filepath.Join(filepath.Dir(name), fmt.Sprintf(".deskmation-extract-%d", time.Now().UnixNano()))
		file, err := root.OpenFile(temporary, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return count, total, err
		}
		reader, err := entry.Open()
		if err != nil {
			file.Close()
			root.Remove(temporary)
			return count, total, err
		}
		written, copyErr := nodeutil.CopyContext(ctx, file, io.LimitReader(reader, int64(maxExtractedBytes)-total+1))
		reader.Close()
		closeErr := file.Close()
		if copyErr != nil || closeErr != nil || total+written > maxExtractedBytes {
			root.Remove(temporary)
			if copyErr != nil {
				return count, total, copyErr
			}
			if closeErr != nil {
				return count, total, closeErr
			}
			return count, total, fmt.Errorf("Archive exceeds the extraction limit")
		}
		if err := root.Rename(temporary, name); err != nil {
			root.Remove(temporary)
			return count, total, err
		}
		count++
		total += written
	}
	return count, total, nil
}

func gzipFile(ctx context.Context, source, destination string) (int64, error) {
	file, err := os.Open(source)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	err = nodeutil.WriteFile(ctx, destination, 0644, func(writer io.Writer) error {
		compressed := gzip.NewWriter(writer)
		_, copyErr := nodeutil.CopyContext(ctx, compressed, file)
		closeErr := compressed.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		return 0, err
	}
	info, err := os.Stat(destination)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func gunzipFile(ctx context.Context, source, destination string) (int64, error) {
	file, err := os.Open(source)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return 0, err
	}
	defer reader.Close()
	var size int64
	err = nodeutil.WriteFile(ctx, destination, 0644, func(writer io.Writer) error {
		var err error
		size, err = nodeutil.CopyContext(ctx, writer, io.LimitReader(reader, maxExtractedBytes+1))
		if size > maxExtractedBytes {
			return fmt.Errorf("File exceeds the 512 MiB extraction limit")
		}
		return err
	})
	return size, err
}
