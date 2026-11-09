package emailsend

import (
	"context"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"deskmation/internal/model"
)

func TestEmailAlternativesAndBinaryAttachments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.txt")
	if err := os.WriteFile(path, []byte("file contents"), 0600); err != nil {
		t.Fatal(err)
	}
	files := []model.BinaryData{{FilePath: path, FileName: "first.txt"}, {FilePath: path, FileName: "second.txt"}}
	data, err := BuildMIMEMessage("from@example.com", []string{"to@example.com"}, nil, "Report", "both", "<p>Report</p>", "Report", "reply@example.com", files)
	if err != nil {
		t.Fatal(err)
	}
	message, err := mail.ReadMessage(strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if message.Header.Get("Reply-To") != "reply@example.com" || message.Header.Get("Bcc") != "" {
		t.Fatal("incorrect recipient headers")
	}
	_, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(message.Body, params["boundary"])
	body, err := reader.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	kind, params, err := mime.ParseMediaType(body.Header.Get("Content-Type"))
	if err != nil || kind != "multipart/alternative" {
		t.Fatalf("incorrect body: %s, %v", kind, err)
	}
	alternatives := multipart.NewReader(body, params["boundary"])
	for _, expected := range []string{"Report", "<p>Report</p>"} {
		part, err := alternatives.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(part)
		if string(content) != expected {
			t.Fatalf("incorrect alternative: %s", content)
		}
	}
	for _, expected := range []string{"first.txt", "second.txt"} {
		part, err := reader.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, part))
		if err != nil {
			t.Fatal(err)
		}
		if part.FileName() != expected || string(content) != "file contents" {
			t.Fatalf("incorrect attachment: %s, %s", part.FileName(), content)
		}
	}
	host, port, cleanup := startMockSMTPServer(t)
	defer cleanup()
	current := &model.Node{Parameters: map[string]interface{}{"host": host, "port": port, "from": "from@example.com", "to": "to@example.com", "bcc": "hidden@example.com", "binaryProperties": "first, second", "tlsMode": "none", "replyTo": "reply@example.com"}}
	_, err = (&EmailSendNode{}).Execute(context.Background(), nil, current, []model.Item{{JSON: map[string]interface{}{}, Binary: map[string]model.BinaryData{"first": files[0], "second": files[1]}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := sendMailSMTP(context.Background(), host, port, "", "", false, "starttls", "from@example.com", []string{"to@example.com"}, data); err == nil {
		t.Fatal("required STARTTLS must reject an unsupported server")
	}
}
