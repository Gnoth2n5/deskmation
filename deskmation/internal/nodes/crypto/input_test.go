package crypto

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestBinaryInputRequiresHashAction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	input := []model.Item{{Binary: map[string]model.BinaryData{"data": {FilePath: path}}}}
	for _, action := range []string{"base64Encode", "base64Decode"} {
		current := &model.Node{Parameters: map[string]interface{}{"action": action, "binaryData": true}}
		if _, err := (&CryptoNode{}).Execute(context.Background(), nil, current, input); err == nil {
			t.Fatalf("%s must reject binary input", action)
		}
	}
}
