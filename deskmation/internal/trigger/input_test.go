package trigger

import (
	"bytes"
	"deskmation/internal/model"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMultipartInputAndRouteParameters(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	writer.WriteField("name", "example")
	part, err := writer.CreateFormFile("upload", "file.txt")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte("contents"))
	writer.Close()
	request := httptest.NewRequest("POST", "/webhook/users/42", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	parsed, binary, err := parseRequest(request, httptest.NewRecorder())
	if err != nil {
		t.Fatal(err)
	}
	if parsed.(map[string]interface{})["name"] != "example" || binary["upload"].FileSize != 8 || !binary["upload"].Temporary {
		t.Fatal("Multipart fields were lost")
	}
	if _, err := os.Stat(binary["upload"].FilePath + model.OwnedBinarySuffix); err != nil {
		t.Fatal("The upload has no ownership record")
	}
	params, ok := matchRoute("users/:id", "users/42")
	if !ok || params["id"] != "42" {
		t.Fatal("Route parameters were not captured")
	}
}
func TestTextAndBinaryResponses(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	text := httptest.NewRecorder()
	if err := sendReply(text, request, model.WebhookReply{Mode: "text", Status: 201, Body: "plain text"}); err != nil || text.Body.String() != "plain text" {
		t.Fatal("Text response was JSON encoded")
	}
	path := t.TempDir() + "/data.bin"
	os.WriteFile(path, []byte("binary"), 0600)
	binary := httptest.NewRecorder()
	if err := sendReply(binary, request, model.WebhookReply{Mode: "binary", Status: 200, Binary: model.BinaryData{FilePath: path, FileName: "data.bin", MimeType: "application/octet-stream"}}); err != nil || binary.Body.String() != "binary" {
		t.Fatal("Binary response was lost")
	}
}
