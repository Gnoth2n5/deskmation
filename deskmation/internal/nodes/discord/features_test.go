package discord

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestDiscordEmbedAndFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, _, err := r.FormFile("files[0]")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		var payload map[string]interface{}
		if err := json.Unmarshal([]byte(r.FormValue("payload_json")), &payload); err != nil {
			t.Error(err)
		}
		if string(data) != "sample" || len(payload["embeds"].([]interface{})) != 1 {
			t.Errorf("incorrect payload: %+v", payload)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	current := &model.Node{Parameters: map[string]interface{}{"webhookUrl": server.URL, "embeds": `[{"title":"Report"}]`, "sendBinary": true, "allowedMentions": `{"parse":[]}`}}
	_, err := (&DiscordNode{}).Execute(context.Background(), nil, current, []model.Item{{JSON: map[string]interface{}{}, Binary: map[string]model.BinaryData{"data": {FilePath: path}}}})
	if err != nil {
		t.Fatal(err)
	}
}
