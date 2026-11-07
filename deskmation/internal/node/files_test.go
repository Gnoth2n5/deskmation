package node

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestFailedWriteKeepsPreviousFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep.txt")
	if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	err := WriteFile(context.Background(), path, 0644, func(writer io.Writer) error {
		_, _ = writer.Write([]byte("partial"))
		return fmt.Errorf("test write failure")
	})
	data, readErr := os.ReadFile(path)
	if err == nil || readErr != nil || string(data) != "previous" {
		t.Fatalf("previous file changed: %q, %v", data, err)
	}
}
