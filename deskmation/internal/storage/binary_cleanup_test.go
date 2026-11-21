package storage

import (
	"deskmation/internal/model"
	"os"
	"path/filepath"
	"testing"
)

func TestCleanupKeepsReferencedAndUnownedFiles(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := model.GetBinaryTempDir()
	s, err := NewStorage(filepath.Join(filepath.Dir(root), "cleanup.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owned := filepath.Join(root, "owned.bin")
	pinned := filepath.Join(root, "pinned.bin")
	source := filepath.Join(root, "source.bin")
	for _, path := range []string{owned, pinned, source} {
		if err := os.WriteFile(path, []byte("file"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{owned, pinned} {
		if err := model.TrackBinaryFile(path); err != nil {
			t.Fatal(err)
		}
	}
	wf := &model.Workflow{ID: "pinned", PinData: map[string][][]model.Item{"node": {{{JSON: map[string]interface{}{}, Binary: map[string]model.BinaryData{"data": {FilePath: pinned, Temporary: true}}}}}}}
	if err := s.SaveDraft(wf); err != nil {
		t.Fatal(err)
	}
	count, err := s.PruneBinaryFiles(0)
	if err != nil || count != 1 {
		t.Fatalf("Cleanup: %d %v", count, err)
	}
	for _, path := range []string{pinned, source} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal("Cleanup removed a referenced or source file")
		}
	}
}
