package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestFileSystemNode_WriteAndRead(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "fs_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	filePath := filepath.Join(tempDir, "data.json")
	n := &FileSystemNode{}

	// 1. Write
	writeNode := &model.Node{
		ID:   "fs_write",
		Type: "deskmation.fileSystem",
		Parameters: map[string]interface{}{
			"operation": "write",
			"filePath":  filePath,
			"content":   `{"status": "ok", "count": 42}`,
		},
	}
	_, err = n.Execute(context.Background(), nil, writeNode, nil)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// 2. Read
	readNode := &model.Node{
		ID:   "fs_read",
		Type: "deskmation.fileSystem",
		Parameters: map[string]interface{}{
			"operation": "read",
			"filePath":  filePath,
		},
	}
	res, err := n.Execute(context.Background(), nil, readNode, nil)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 read output item, got %+v", res)
	}

	dataMap, ok := res[0][0].JSON["data"].(map[string]interface{})
	if !ok || dataMap["status"] != "ok" {
		t.Errorf("Unexpected read data: %+v", res[0][0].JSON)
	}

	// 3. Test Write with Expressions
	exprFile := filepath.Join(tempDir, "user_{{ $json.userId }}.txt")
	writeExpr := &model.Node{
		ID:   "fs_write_expr",
		Type: "deskmation.fileSystem",
		Parameters: map[string]interface{}{
			"operation": "write",
			"filePath":  exprFile,
			"content":   "Hello {{ $json.name.toUpperCase() }}",
		},
	}
	item := model.Item{JSON: map[string]interface{}{"userId": 99, "name": "bob"}}
	_, err = n.Execute(context.Background(), nil, writeExpr, []model.Item{item})
	if err != nil {
		t.Fatalf("Write with expressions failed: %v", err)
	}

	expectedCreatedFile := filepath.Join(tempDir, "user_99.txt")
	contentBytes, err := os.ReadFile(expectedCreatedFile)
	if err != nil {
		t.Fatalf("Failed to read dynamically created file: %v", err)
	}
	if string(contentBytes) != "Hello BOB" {
		t.Errorf("Expected 'Hello BOB', got '%s'", string(contentBytes))
	}
}

func TestFileSystemNode_BinaryAndDirectoryOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "fs_bin_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	n := &FileSystemNode{}

	// Tạo một file ảnh giả lập
	srcImg := filepath.Join(tempDir, "avatar.png")
	fakeBytes := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 1, 2, 3, 4}
	if err := os.WriteFile(srcImg, fakeBytes, 0644); err != nil {
		t.Fatal(err)
	}

	// 1. Test readBinary
	readBinNode := &model.Node{
		ID: "read_bin",
		Parameters: map[string]interface{}{
			"operation": "readBinary",
			"filePath":  srcImg,
		},
	}
	res, err := n.Execute(context.Background(), nil, readBinNode, nil)
	if err != nil {
		t.Fatalf("readBinary failed: %v", err)
	}
	if len(res) == 0 || len(res[0]) == 0 {
		t.Fatalf("readBinary returned empty")
	}
	binItem := res[0][0]
	if binItem.Binary["data"].FileName != "avatar.png" || binItem.Binary["data"].FileSize != int64(len(fakeBytes)) {
		t.Errorf("readBinary metadata incorrect: %+v", binItem.Binary)
	}

	// 2. Test writeBinary sang đường dẫn mới
	destImg := filepath.Join(tempDir, "subfolder", "copied_avatar.png")
	writeBinNode := &model.Node{
		ID: "write_bin",
		Parameters: map[string]interface{}{
			"operation": "writeBinary",
			"filePath":  destImg,
		},
	}
	_, err = n.Execute(context.Background(), nil, writeBinNode, []model.Item{binItem})
	if err != nil {
		t.Fatalf("writeBinary failed: %v", err)
	}
	savedBytes, err := os.ReadFile(destImg)
	if err != nil || len(savedBytes) != len(fakeBytes) {
		t.Errorf("writeBinary did not write expected file: %v", err)
	}

	// 3. Test list directory
	listNode := &model.Node{
		ID: "list_dir",
		Parameters: map[string]interface{}{
			"operation": "list",
			"filePath":  tempDir,
		},
	}
	listRes, err := n.Execute(context.Background(), nil, listNode, nil)
	if err != nil || len(listRes[0]) < 2 {
		t.Fatalf("list directory failed: %v, items: %d", err, len(listRes[0]))
	}

	// 4. Test copy
	copiedPath := filepath.Join(tempDir, "avatar_backup.png")
	copyNode := &model.Node{
		ID: "copy_file",
		Parameters: map[string]interface{}{
			"operation":       "copy",
			"filePath":        srcImg,
			"destinationPath": copiedPath,
		},
	}
	_, err = n.Execute(context.Background(), nil, copyNode, nil)
	if err != nil {
		t.Fatalf("copy failed: %v", err)
	}
	if _, err := os.Stat(copiedPath); err != nil {
		t.Errorf("Copied file does not exist: %v", err)
	}

	// 5. Test delete
	delNode := &model.Node{
		ID: "del_file",
		Parameters: map[string]interface{}{
			"operation": "delete",
			"filePath":  copiedPath,
		},
	}
	_, err = n.Execute(context.Background(), nil, delNode, nil)
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := os.Stat(copiedPath); !os.IsNotExist(err) {
		t.Errorf("Deleted file still exists!")
	}
}
