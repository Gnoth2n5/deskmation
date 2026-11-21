package telegram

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

func TestTelegramBinaryMessage(t *testing.T) {
	for _, operation := range []string{"sendDocument", "sendPhoto"} {
		t.Run(operation, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sample.txt")
			if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/bottest/"+operation {
					t.Errorf("unexpected operation: %s", r.URL.Path)
				}
				if err := r.ParseMultipartForm(1 << 20); err != nil {
					t.Error(err)
					return
				}
				defer r.MultipartForm.RemoveAll()
				field := "document"
				if operation == "sendPhoto" {
					field = "photo"
				}
				file, _, err := r.FormFile(field)
				if err != nil {
					t.Error(err)
					return
				}
				defer file.Close()
				data, _ := io.ReadAll(file)
				if string(data) != "sample" || r.FormValue("reply_parameters") != `{"message_id":42}` {
					t.Errorf("incorrect upload: %s, %s", data, r.FormValue("reply_parameters"))
				}
				_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":43}}`))
			}))
			defer server.Close()
			current := &model.Node{Parameters: map[string]interface{}{"operation": operation, "botToken": "test", "apiEndpoint": server.URL, "chatId": "123", "replyParameters": `{"message_id":42}`}}
			_, err := (&TelegramNode{}).Execute(context.Background(), nil, current, []model.Item{{JSON: map[string]interface{}{}, Binary: map[string]model.BinaryData{"data": {FilePath: path}}}})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
