package httprequest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestSelectedUploadSourceIgnoresTheOtherSource(t *testing.T) {
	file := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(file, []byte("binary source"), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		part, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		defer part.Close()
		data, err := io.ReadAll(part)
		if err != nil || string(data) != "binary source" {
			t.Error("Upload must use the selected binary field")
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	input := []model.Item{{Binary: map[string]model.BinaryData{"data": {FilePath: file}}}}
	current := &model.Node{Parameters: map[string]interface{}{"method": "POST", "url": server.URL, "sendBinary": true, "uploadSource": "binary", "binaryFilePath": "{{ missingValue() }}"}}
	if _, err := (&HTTPRequestNode{}).Execute(context.Background(), nil, current, input); err != nil {
		t.Fatal(err)
	}
	current.Parameters["uploadSource"] = "path"
	current.Parameters["binaryFilePath"] = ""
	if _, err := (&HTTPRequestNode{}).Execute(context.Background(), nil, current, input); err == nil {
		t.Fatal("An empty selected path must not use binary input")
	}
}
