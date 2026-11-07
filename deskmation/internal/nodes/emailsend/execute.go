package emailsend

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// BuildMIMEMessage formats headers, body and optional attachments into RFC 822 MIME bytes
func BuildMIMEMessage(from string, toList, ccList []string, subject, bodyType, body, attachmentPath string) ([]byte, error) {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("From: %s\r\n", from))
	buf.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(toList, ", ")))
	if len(ccList) > 0 {
		buf.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(ccList, ", ")))
	}
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	buf.WriteString("MIME-Version: 1.0\r\n")

	contentType := "text/html"
	if bodyType == "plain" {
		contentType = "text/plain"
	}

	if attachmentPath != "" {
		fileData, err := os.ReadFile(attachmentPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read attachment file at %s: %w", attachmentPath, err)
		}
		fileName := filepath.Base(attachmentPath)
		boundary := fmt.Sprintf("boundary_%d", time.Now().UnixNano())

		buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n\r\n", boundary))

		// Body part
		buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		buf.WriteString(fmt.Sprintf("Content-Type: %s; charset=\"UTF-8\"\r\n", contentType))
		buf.WriteString("Content-Transfer-Encoding: 7bit\r\n\r\n")
		buf.WriteString(body)
		buf.WriteString("\r\n\r\n")

		// Attachment part
		buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		buf.WriteString(fmt.Sprintf("Content-Type: application/octet-stream; name=\"%s\"\r\n", fileName))
		buf.WriteString("Content-Transfer-Encoding: base64\r\n")
		buf.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n\r\n", fileName))

		b64 := base64.StdEncoding.EncodeToString(fileData)
		for i := 0; i < len(b64); i += 76 {
			buf.WriteString(b64[i:min(i+76, len(b64))] + "\r\n")
		}
		buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else {
		buf.WriteString(fmt.Sprintf("Content-Type: %s; charset=\"UTF-8\"\r\n\r\n", contentType))
		buf.WriteString(body)
	}

	return buf.Bytes(), nil
}

// sendMailSMTP handles sending email via standard smtp.SendMail or direct TLS connection
func sendMailSMTP(ctx context.Context, host string, port int, user, password string, secure bool, from string, recipients []string, msg []byte) error {
	address := net.JoinHostPort(host, strconv.Itoa(port))
	connection, err := (&net.Dialer{Timeout: 30 * time.Second}).DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer connection.Close()
	rawConnection := connection
	stop := context.AfterFunc(ctx, func() { _ = rawConnection.Close() })
	defer stop()
	deadline := time.Now().Add(30 * time.Second)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	if err := connection.SetDeadline(deadline); err != nil {
		return err
	}
	config := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	if secure || port == 465 {
		encrypted := tls.Client(connection, config)
		if err := encrypted.HandshakeContext(ctx); err != nil {
			return err
		}
		connection = encrypted
	}
	client, err := smtp.NewClient(connection, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if !secure && port != 465 {
		if available, _ := client.Extension("STARTTLS"); available {
			if err := client.StartTLS(config); err != nil {
				return err
			}
		}
	}
	if user != "" && password != "" {
		if err := client.Auth(smtp.PlainAuth("", user, password, host)); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient); err != nil {
			return err
		}
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(msg); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

// Execute thực hiện gửi email qua SMTP server
func (n *EmailSendNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	// 1. Resolve credentials
	var credData map[string]interface{}
	if node.Credentials != nil {
		if credID, ok := node.Credentials["smtp"]; ok && credID != "" && execCtx != nil {
			credData = execCtx.GetCredential(credID)
		}
	}

	getVal := func(key, def string) string {
		if credData != nil {
			if v, ok := credData[key]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); strings.TrimSpace(s) != "" {
					return strings.TrimSpace(s)
				}
			}
		}
		if v, ok := node.Parameters[key]; ok && v != nil {
			if s := fmt.Sprintf("%v", v); strings.TrimSpace(s) != "" {
				eval, err := expr.EvaluateString(s, currentItem, inputItems, execCtx)
				if err == nil && strings.TrimSpace(eval) != "" {
					return strings.TrimSpace(eval)
				}
				return strings.TrimSpace(s)
			}
		}
		return def
	}

	host := getVal("host", "smtp.gmail.com")
	portStr := getVal("port", "587")
	port, _ := strconv.Atoi(portStr)
	if port <= 0 {
		port = 587
	}
	user := getVal("user", "")
	password := getVal("password", "")

	secure := false
	if credData != nil {
		if s, ok := credData["secure"].(bool); ok {
			secure = s
		}
	}
	if !secure {
		if s, ok := node.Parameters["secure"].(bool); ok {
			secure = s
		}
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: map[string]interface{}{}}}
	}

	var outputItems []model.Item
	for _, item := range itemsToProcess {
		from := getVal("from", user)
		if from == "" {
			return nil, fmt.Errorf("sender 'from' email is required")
		}

		rawTo, _ := node.Parameters["to"].(string)
		evalTo, err := expr.EvaluateString(rawTo, item, inputItems, execCtx)
		if err != nil {
			evalTo = rawTo
		}
		if strings.TrimSpace(evalTo) == "" {
			return nil, fmt.Errorf("recipient 'to' email is required")
		}

		var toList []string
		for _, e := range strings.Split(evalTo, ",") {
			if trimmed := strings.TrimSpace(e); trimmed != "" {
				toList = append(toList, trimmed)
			}
		}

		var ccList []string
		rawCC, _ := node.Parameters["cc"].(string)
		if rawCC != "" {
			evalCC, _ := expr.EvaluateString(rawCC, item, inputItems, execCtx)
			for _, e := range strings.Split(evalCC, ",") {
				if trimmed := strings.TrimSpace(e); trimmed != "" {
					ccList = append(ccList, trimmed)
				}
			}
		}

		var bccList []string
		rawBCC, _ := node.Parameters["bcc"].(string)
		if rawBCC != "" {
			evalBCC, _ := expr.EvaluateString(rawBCC, item, inputItems, execCtx)
			for _, e := range strings.Split(evalBCC, ",") {
				if trimmed := strings.TrimSpace(e); trimmed != "" {
					bccList = append(bccList, trimmed)
				}
			}
		}

		rawSub, _ := node.Parameters["subject"].(string)
		subject, err := expr.EvaluateString(rawSub, item, inputItems, execCtx)
		if err != nil {
			subject = rawSub
		}

		bodyType, _ := node.Parameters["bodyType"].(string)
		if bodyType == "" {
			bodyType = "html"
		}

		rawBody, _ := node.Parameters["body"].(string)
		body, err := expr.EvaluateString(rawBody, item, inputItems, execCtx)
		if err != nil {
			body = rawBody
		}

		rawAttach, _ := node.Parameters["attachmentPath"].(string)
		attachPath, err := expr.EvaluateString(rawAttach, item, inputItems, execCtx)
		if err != nil {
			attachPath = rawAttach
		}
		attachPath = strings.TrimSpace(attachPath)

		msgBytes, err := BuildMIMEMessage(from, toList, ccList, subject, bodyType, body, attachPath)
		if err != nil {
			return nil, fmt.Errorf("failed to construct email message: %w", err)
		}

		var allRecipients []string
		allRecipients = append(allRecipients, toList...)
		allRecipients = append(allRecipients, ccList...)
		allRecipients = append(allRecipients, bccList...)

		if err := sendMailSMTP(ctx, host, port, user, password, secure, from, allRecipients, msgBytes); err != nil {
			return nil, fmt.Errorf("failed to send email via SMTP (%s:%d): %w", host, port, err)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"success": true,
				"from":    from,
				"to":      toList,
				"subject": subject,
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}
