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
}
