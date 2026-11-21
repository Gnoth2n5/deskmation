package emailtrigger

import (
	"bytes"
	"context"
	"deskmation/internal/model"
	"fmt"
	oldimap "github.com/emersion/go-imap"
	"github.com/emersion/go-imap/backend/memory"
	"github.com/emersion/go-imap/server"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

const sampleMail = "From: Sender <sender@example.org>\r\nTo: receiver@example.org\r\nSubject: =?UTF-8?B?SGVsbG8=?=\r\nMessage-ID: <sample@example.org>\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=sample\r\n\r\n--sample\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHello workflow\r\n--sample\r\nContent-Type: text/plain\r\nContent-Disposition: attachment; filename=\"../../invoice.txt\"\r\nContent-Transfer-Encoding: base64\r\n\r\nSGVsbG8=\r\n--sample--\r\n"

func TestParseMessageKeepsTextAndAttachments(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("This test requires an isolated configuration directory")
	}
	folder := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", folder)
	t.Setenv("APPDATA", folder)
	item, err := ParseMessage(context.Background(), []byte(sampleMail))
	if err != nil {
		t.Fatal(err)
	}
	if item.JSON["subject"] != "Hello" || item.JSON["text"] != "Hello workflow" {
		t.Fatalf("Unexpected mail data: %+v", item.JSON)
	}
	file := item.Binary["attachment_0"]
	if file.FileName != "invoice.txt" || !file.Temporary || !filepath.IsAbs(file.FilePath) {
		t.Fatalf("Unexpected attachment: %+v", file)
	}
	data, err := os.ReadFile(file.FilePath)
	if err != nil || string(data) != "Hello" {
		t.Fatalf("Attachment data was lost: %v", err)
	}
}

func TestPollAdvancesOnlyAfterDelivery(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("This test requires an isolated configuration directory")
	}
	folder := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", folder)
	t.Setenv("APPDATA", folder)
	backend := memory.New()
	user, err := backend.Login(&oldimap.ConnInfo{}, "username", "password")
	if err != nil {
		t.Fatal(err)
	}
	mailbox, err := user.GetMailbox("INBOX")
	if err != nil {
		t.Fatal(err)
	}
	if err := mailbox.CreateMessage(nil, time.Now(), bytes.NewBufferString(sampleMail)); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	service := server.New(backend)
	service.AllowInsecureAuth = true
	go func() { _ = service.Serve(listener) }()
	defer service.Close()
	host, portText, _ := net.SplitHostPort(listener.Addr().String())
	var port int
	fmt.Sscan(portText, &port)
	credential := map[string]interface{}{"host": host, "port": port, "user": "username", "password": "password", "tlsMode": "none"}
	current := model.Node{Parameters: map[string]interface{}{"mailbox": "INBOX"}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cursor, err := Poll(ctx, current, credential, Cursor{}, func(next Cursor, item model.Item) error { return fmt.Errorf("Delivery did not finish") })
	if err == nil || cursor.UID != 0 {
		t.Fatalf("A failed delivery must not advance the cursor: %+v, %v", cursor, err)
	}
	calls := 0
	cursor, err = Poll(ctx, current, credential, cursor, func(next Cursor, item model.Item) error {
		calls++
		if item.JSON["subject"] != "Hello" {
			t.Fatal("The fetched message is incomplete")
		}
		return nil
	})
	if err != nil || calls != 1 || cursor.UID == 0 || cursor.UIDValidity != 1 {
		t.Fatalf("Unexpected delivery state: %+v, %d, %v", cursor, calls, err)
	}
	_, err = Poll(ctx, current, credential, cursor, func(next Cursor, item model.Item) error {
		t.Error("Already delivered mail must not repeat")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	cursor.UIDValidity = 999
	_, err = Poll(ctx, current, credential, cursor, func(next Cursor, item model.Item) error { calls++; return nil })
	if err != nil || calls != 2 {
		t.Fatal("A new mailbox UID validity must reset the cursor")
	}
}
