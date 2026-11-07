package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCopyKeepsSameFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.txt")
	if err := os.WriteFile(path, []byte("keep these bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	_, _ = copyFile(context.Background(), path, path)
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "keep these bytes" {
		t.Fatalf("source changed: %q, %v", data, err)
	}
}
