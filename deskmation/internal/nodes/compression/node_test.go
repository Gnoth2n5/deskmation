package compression

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestCompression_ZipAndUnzip(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "comp_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	srcDir := filepath.Join(tempDir, "src")
	_ = os.MkdirAll(srcDir, 0755)
	_ = os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("content 1"), 0644)
	_ = os.WriteFile(filepath.Join(srcDir, "file2.txt"), []byte("content 2"), 0644)

	zipFile := filepath.Join(tempDir, "output.zip")
	destDir := filepath.Join(tempDir, "extracted")

	n := &CompressionNode{}

	// 1. Zip
	zipNode := &model.Node{
		ID:   "zip_1",
		Type: "deskmation.compression",
		Parameters: map[string]interface{}{
			"operation":       "zip",
			"sourcePath":      srcDir,
			"destinationPath": zipFile,
		},
	}
	res, err := n.Execute(context.Background(), nil, zipNode, nil)
	if err != nil {
		t.Fatalf("Zip failed: %v", err)
	}
	if res[0][0].JSON["filesCount"] != 2 {
		t.Errorf("Expected 2 files zipped, got %v", res[0][0].JSON["filesCount"])
	}

	// 2. Unzip
	unzipNode := &model.Node{
		ID:   "unzip_1",
		Type: "deskmation.compression",
		Parameters: map[string]interface{}{
			"operation":       "unzip",
			"sourcePath":      zipFile,
			"destinationPath": destDir,
		},
	}
	res2, err := n.Execute(context.Background(), nil, unzipNode, nil)
	if err != nil {
		t.Fatalf("Unzip failed: %v", err)
	}
	if res2[0][0].JSON["filesCount"] != 2 {
		t.Errorf("Expected 2 files unzipped, got %v", res2[0][0].JSON["filesCount"])
	}

	// Check content
	content1, err := os.ReadFile(filepath.Join(destDir, "file1.txt"))
	if err != nil || string(content1) != "content 1" {
		t.Errorf("Extracted file1 content mismatch: %v, %s", err, string(content1))
	}
}

func TestCompression_GzipAndGunzip(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "gzip_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	srcFile := filepath.Join(tempDir, "source.txt")
	_ = os.WriteFile(srcFile, []byte("gzip sample data 1234567890"), 0644)

	gzFile := filepath.Join(tempDir, "source.txt.gz")
	outFile := filepath.Join(tempDir, "restored.txt")

	n := &CompressionNode{}

	// 1. Gzip
	gzipNode := &model.Node{
		ID:   "gzip_1",
		Type: "deskmation.compression",
		Parameters: map[string]interface{}{
			"operation":       "gzip",
			"sourcePath":      srcFile,
			"destinationPath": gzFile,
		},
	}
	_, err = n.Execute(context.Background(), nil, gzipNode, nil)
	if err != nil {
		t.Fatalf("Gzip failed: %v", err)
	}

	// 2. Gunzip
	gunzipNode := &model.Node{
		ID:   "gunzip_1",
		Type: "deskmation.compression",
		Parameters: map[string]interface{}{
			"operation":       "gunzip",
			"sourcePath":      gzFile,
			"destinationPath": outFile,
		},
	}
	_, err = n.Execute(context.Background(), nil, gunzipNode, nil)
	if err != nil {
		t.Fatalf("Gunzip failed: %v", err)
	}

	restored, err := os.ReadFile(outFile)
	if err != nil || string(restored) != "gzip sample data 1234567890" {
		t.Errorf("Restored data mismatch: %v, %s", err, string(restored))
	}
}

