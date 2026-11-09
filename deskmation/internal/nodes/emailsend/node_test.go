package emailsend

import (
	"bufio"
	"context"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"deskmation/internal/model"
)

func TestEmailSendNode_Descriptor(t *testing.T) {
	node := &EmailSendNode{}
	desc := node.Descriptor()
	if desc.Type != "deskmation.emailSend" {
		t.Fatalf("Expected type deskmation.emailSend, got %s", desc.Type)
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0] != "main" {
		t.Fatalf("Expected main output, got %v", desc.Outputs)
	}
}

func TestBuildMIMEMessage_Plain(t *testing.T) {
	from := "sender@example.com"
	to := []string{"to1@example.com", "to2@example.com"}
	cc := []string{"cc@example.com"}
	subject := "Test Plain Email"
	body := "Hello World!"

	msg, err := BuildMIMEMessage(from, to, cc, subject, "plain", body, "", "", nil)
	if err != nil {
		t.Fatalf("Failed to build message: %v", err)
	}

	str := string(msg)
	if !strings.Contains(str, "From: sender@example.com\r\n") {
		t.Errorf("Missing From header")
	}
	if !strings.Contains(str, "To: to1@example.com, to2@example.com\r\n") {
		t.Errorf("Missing To header")
	}
	if !strings.Contains(str, "Cc: cc@example.com\r\n") {
		t.Errorf("Missing Cc header")
	}
	if !strings.Contains(str, "Subject: Test Plain Email\r\n") {
		t.Errorf("Missing Subject header")
	}
	if !strings.Contains(str, "Content-Type: text/plain; charset=\"UTF-8\"") {
		t.Errorf("Missing text/plain content-type")
	}
	if !strings.Contains(str, "Hello World!") {
		t.Errorf("Missing body content")
	}
}

func TestBuildMIMEMessage_WithAttachment(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "email-attach-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	filePath := filepath.Join(tmpDir, "report.txt")
	if err := os.WriteFile(filePath, []byte("Monthly Report Data 2026"), 0600); err != nil {
		t.Fatal(err)
	}

	from := "sender@example.com"
	to := []string{"boss@example.com"}
	subject := "Monthly Report"
	body := "<h1>Please find attached</h1>"

	msg, err := BuildMIMEMessage(from, to, nil, subject, "html", body, "", "", []model.BinaryData{{FilePath: filePath}})
	if err != nil {
		t.Fatalf("Failed to build message with attachment: %v", err)
	}

	str := string(msg)
	if !strings.Contains(str, "multipart/mixed") {
		t.Errorf("Expected multipart/mixed content-type")
	}
	if !strings.Contains(str, "filename=report.txt") {
		t.Errorf("Expected filename header for attachment")
	}
	if !strings.Contains(str, "Content-Transfer-Encoding: base64") {
		t.Errorf("Expected base64 transfer encoding")
	}
	if !strings.Contains(str, "TW9udGhseSBSZXBvcnQgRGF0YSAyMDI2") { // base64 of "Monthly Report Data 2026"
		t.Errorf("Expected base64 encoded content of report.txt")
	}
}

func startMockSMTPServer(t *testing.T) (string, int, func()) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to start mock smtp server: %v", err)
	}

	addr := l.Addr().(*net.TCPAddr)
	stop := make(chan struct{})

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				select {
				case <-stop:
					return
				default:
					return
				}
			}

			go func(c net.Conn) {
				defer c.Close()
				reader := bufio.NewReader(c)
				writer := bufio.NewWriter(c)

				writer.WriteString("220 mock.smtp.test Simple Mail Transfer Service Ready\r\n")
				writer.Flush()

				inData := false
				for {
					line, err := reader.ReadString('\n')
					if err != nil {
						break
					}
					trimmed := strings.TrimRight(line, "\r\n")

					if inData {
						if trimmed == "." {
							inData = false
							writer.WriteString("250 2.0.0 OK: message queued\r\n")
							writer.Flush()
						}
						continue
					}

					cmd := strings.ToUpper(trimmed)
					switch {
					case strings.HasPrefix(cmd, "HELO") || strings.HasPrefix(cmd, "EHLO"):
						writer.WriteString("250-mock.smtp.test\r\n250 SIZE 10240000\r\n")
						writer.Flush()
					case strings.HasPrefix(cmd, "MAIL FROM:"):
						writer.WriteString("250 2.1.0 Sender OK\r\n")
						writer.Flush()
					case strings.HasPrefix(cmd, "RCPT TO:"):
						writer.WriteString("250 2.1.5 Recipient OK\r\n")
						writer.Flush()
					case strings.HasPrefix(cmd, "DATA"):
						inData = true
						writer.WriteString("354 Start mail input; end with <CRLF>.<CRLF>\r\n")
						writer.Flush()
					case strings.HasPrefix(cmd, "QUIT"):
						writer.WriteString("221 2.0.0 Bye\r\n")
						writer.Flush()
						return
					default:
						writer.WriteString("250 OK\r\n")
						writer.Flush()
					}
				}
			}(conn)
		}
	}()

	cleanup := func() {
		close(stop)
		l.Close()
	}

	return addr.IP.String(), addr.Port, cleanup
}

func TestEmailSendNode_Execute_Success(t *testing.T) {
	host, port, cleanup := startMockSMTPServer(t)
	defer cleanup()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &EmailSendNode{}

	node := &model.Node{
		ID:   "email-1",
		Type: "deskmation.emailSend",
		Parameters: map[string]interface{}{
			"host":     host,
			"port":     port,
			"from":     "alerts@deskmation.local",
			"to":       "admin@deskmation.local, dev@deskmation.local",
			"subject":  "Status: {{ $json.status }}",
			"body":     "<p>Everything is running smoothly.</p>",
			"bodyType": "html",
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"status": "Green"}},
	}

	res, err := nodeRunner.Execute(ctx, execCtx, node, inputItems)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 result item, got %v", res)
	}

	item := res[0][0].JSON
	if item["success"] != true {
		t.Errorf("Expected success = true")
	}
	if item["subject"] != "Status: Green" {
		t.Errorf("Expected subject 'Status: Green', got %v", item["subject"])
	}
}

func TestEmailSendNode_Execute_WithCredential(t *testing.T) {
	host, port, cleanup := startMockSMTPServer(t)
	defer cleanup()

	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("smtp-cred", map[string]interface{}{
		"host": host,
		"port": strconv.Itoa(port),
		"from": "cred-sender@example.com",
	})

	node := &model.Node{
		ID: "email-cred",
		Credentials: map[string]string{
			"smtp": "smtp-cred",
		},
		Parameters: map[string]interface{}{
			"to":      "user@example.com",
			"subject": "Ping",
			"body":    "Hello",
		},
	}

	nodeRunner := &EmailSendNode{}
	res, err := nodeRunner.Execute(ctx, execCtx, node, nil)
	if err != nil {
		t.Fatalf("Execute with credential failed: %v", err)
	}

	if res[0][0].JSON["from"] != "cred-sender@example.com" {
		t.Errorf("Expected from from credential, got %v", res[0][0].JSON["from"])
	}
}

func TestEmailSendNode_Validations(t *testing.T) {
	ctx := context.Background()
	execCtx := model.NewExecutionContext(&model.Workflow{})
	nodeRunner := &EmailSendNode{}

	// 1. Missing from
	n1 := &model.Node{
		ID:         "n1",
		Parameters: map[string]interface{}{"to": "test@example.com", "subject": "hi", "body": "hi"},
	}
	_, err := nodeRunner.Execute(ctx, execCtx, n1, nil)
	if err == nil || !strings.Contains(err.Error(), "from") {
		t.Errorf("Expected missing from error, got %v", err)
	}

	// 2. Missing to
	n2 := &model.Node{
		ID:         "n2",
		Parameters: map[string]interface{}{"from": "test@example.com", "subject": "hi", "body": "hi"},
	}
	_, err = nodeRunner.Execute(ctx, execCtx, n2, nil)
	if err == nil || !strings.Contains(err.Error(), "to") {
		t.Errorf("Expected missing to error, got %v", err)
	}
}
