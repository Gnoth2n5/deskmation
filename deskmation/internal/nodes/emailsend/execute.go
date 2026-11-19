package emailsend

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"mime/multipart"
	"net"
	"net/smtp"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

// BuildMIMEMessage keeps BCC recipients out of message headers.
func BuildMIMEMessage(from string, toList, ccList []string, subject, bodyType, body, plainBody, replyTo string, attachments []model.BinaryData) ([]byte, error) {
	for _, value := range append([]string{from, subject, replyTo}, append(toList, ccList...)...) {
		if strings.ContainsAny(value, "\r\n") {
			return nil, fmt.Errorf("Email headers must use one line")
		}
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: %s\r\nTo: %s\r\n", from, strings.Join(toList, ", "))
	if len(ccList) > 0 {
		fmt.Fprintf(&buf, "Cc: %s\r\n", strings.Join(ccList, ", "))
	}
	if replyTo != "" {
		fmt.Fprintf(&buf, "Reply-To: %s\r\n", replyTo)
	}
	fmt.Fprintf(&buf, "Subject: %s\r\nMIME-Version: 1.0\r\n", mime.QEncoding.Encode("UTF-8", subject))
	contentType := "text/html"
	if bodyType == "plain" {
		contentType = "text/plain"
	}
	var content bytes.Buffer
	if bodyType == "both" {
		alternative := multipart.NewWriter(&content)
		contentType = mime.FormatMediaType("multipart/alternative", map[string]string{"boundary": alternative.Boundary()})
		for _, part := range []struct{ mime, text string }{{"text/plain", plainBody}, {"text/html", body}} {
			header := textproto.MIMEHeader{"Content-Type": {part.mime + `; charset="UTF-8"`}}
			writer, err := alternative.CreatePart(header)
			if err != nil {
				return nil, err
			}
			if _, err := writer.Write([]byte(part.text)); err != nil {
				return nil, err
			}
		}
		if err := alternative.Close(); err != nil {
			return nil, err
		}
	} else {
		content.WriteString(body)
		contentType += `; charset="UTF-8"`
	}
	if len(attachments) == 0 {
		fmt.Fprintf(&buf, "Content-Type: %s\r\n\r\n", contentType)
		buf.Write(content.Bytes())
		return buf.Bytes(), nil
	}
	mixed := multipart.NewWriter(&buf)
	fmt.Fprintf(&buf, "Content-Type: multipart/mixed; boundary=%q\r\n\r\n", mixed.Boundary())
	part, err := mixed.CreatePart(textproto.MIMEHeader{"Content-Type": {contentType}})
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(content.Bytes()); err != nil {
		return nil, err
	}
	for _, attachment := range attachments {
		data, err := os.ReadFile(attachment.FilePath)
		if err != nil {
			return nil, fmt.Errorf("Attachment could not be read: %w", err)
		}
		name := attachment.FileName
		if name == "" {
			name = filepath.Base(attachment.FilePath)
		}
		kind := attachment.MimeType
		if kind == "" {
			kind = "application/octet-stream"
		}
		part, err := mixed.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {mime.FormatMediaType(kind, map[string]string{"name": name})},
			"Content-Disposition":       {mime.FormatMediaType("attachment", map[string]string{"filename": name})},
			"Content-Transfer-Encoding": {"base64"},
		})
		if err != nil {
			return nil, err
		}
		encoded := base64.StdEncoding.EncodeToString(data)
		for offset := 0; offset < len(encoded); offset += 76 {
			if _, err := fmt.Fprint(part, encoded[offset:min(offset+76, len(encoded))]+"\r\n"); err != nil {
				return nil, err
			}
		}
	}
	if err := mixed.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// sendMailSMTP handles sending email via standard smtp.SendMail or direct TLS connection
func sendMailSMTP(ctx context.Context, host string, port int, user, password string, secure bool, tlsMode string, from string, recipients []string, msg []byte) error {
	if tlsMode == "" {
		tlsMode = "auto"
	}
	if tlsMode != "auto" && tlsMode != "tls" && tlsMode != "starttls" && tlsMode != "none" {
		return fmt.Errorf("Select a supported TLS mode")
	}
	encryptedConnection := tlsMode == "tls" || (tlsMode == "auto" && (secure || port == 465))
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
	if encryptedConnection {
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
	if !encryptedConnection && tlsMode != "none" {
		available, _ := client.Extension("STARTTLS")
		if tlsMode == "starttls" && !available {
			return fmt.Errorf("The SMTP server does not support STARTTLS")
		}
		if available {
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

	getVal := func(key, def string) (string, error) {
		if credData != nil {
			if v, ok := credData[key]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); strings.TrimSpace(s) != "" {
					return strings.TrimSpace(s), nil
				}
			}
		}
		if v, ok := node.Parameters[key]; ok && v != nil {
			if s := fmt.Sprintf("%v", v); strings.TrimSpace(s) != "" {
				eval, err := expr.EvaluateString(s, currentItem, inputItems, execCtx)
				if err != nil {
					return "", err
				}
				if strings.TrimSpace(eval) != "" {
					return strings.TrimSpace(eval), nil
				}
				return strings.TrimSpace(s), nil
			}
		}
		return def, nil
	}

	host, err := getVal("host", "smtp.gmail.com")
	if err != nil {
		return nil, err
	}
	portStr, err := getVal("port", "587")
	if err != nil {
		return nil, err
	}
	port, _ := strconv.Atoi(portStr)
	if port <= 0 {
		port = 587
	}
	user, err := getVal("user", "")
	if err != nil {
		return nil, err
	}
	password, err := getVal("password", "")
	if err != nil {
		return nil, err
	}
	tlsMode, err := getVal("tlsMode", "auto")
	if err != nil {
		return nil, err
	}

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
		from, err := getVal("from", user)
		if err != nil {
			return nil, err
		}
		if from == "" {
			return nil, fmt.Errorf("sender 'from' email is required")
		}

		rawTo, _ := node.Parameters["to"].(string)
		evalTo, err := expr.EvaluateString(rawTo, item, inputItems, execCtx)
		if err != nil {
			return nil, err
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
			evalCC, err := expr.EvaluateString(rawCC, item, inputItems, execCtx)
			if err != nil {
				return nil, err
			}
			for _, e := range strings.Split(evalCC, ",") {
				if trimmed := strings.TrimSpace(e); trimmed != "" {
					ccList = append(ccList, trimmed)
				}
			}
		}

		var bccList []string
		rawBCC, _ := node.Parameters["bcc"].(string)
		if rawBCC != "" {
			evalBCC, err := expr.EvaluateString(rawBCC, item, inputItems, execCtx)
			if err != nil {
				return nil, err
			}
			for _, e := range strings.Split(evalBCC, ",") {
				if trimmed := strings.TrimSpace(e); trimmed != "" {
					bccList = append(bccList, trimmed)
				}
			}
		}

		rawSub, _ := node.Parameters["subject"].(string)
		subject, err := expr.EvaluateString(rawSub, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}

		bodyType, _ := node.Parameters["bodyType"].(string)
		if bodyType == "" {
			bodyType = "html"
		}

		rawBody, _ := node.Parameters["body"].(string)
		body, err := expr.EvaluateString(rawBody, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}

		rawAttach, _ := node.Parameters["attachmentPath"].(string)
		attachPath, err := expr.EvaluateString(rawAttach, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
		attachPath = strings.TrimSpace(attachPath)

		attachments := []model.BinaryData{}
		if attachPath != "" {
			attachments = append(attachments, model.BinaryData{FilePath: attachPath})
		}
		rawProperties, _ := node.Parameters["binaryProperties"].(string)
		for _, field := range strings.Split(rawProperties, ",") {
			field = strings.TrimSpace(field)
			if field == "" {
				continue
			}
			file, exists := item.Binary[field]
			if !exists {
				return nil, fmt.Errorf("Input binary field %q is unavailable", field)
			}
			attachments = append(attachments, file)
		}
		rawReply, _ := node.Parameters["replyTo"].(string)
		replyTo, err := expr.EvaluateString(rawReply, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
		rawPlain, _ := node.Parameters["plainBody"].(string)
		plainBody, err := expr.EvaluateString(rawPlain, item, inputItems, execCtx)
		if err != nil {
			return nil, err
		}
		msgBytes, err := BuildMIMEMessage(from, toList, ccList, subject, bodyType, body, plainBody, replyTo, attachments)
		if err != nil {
			return nil, fmt.Errorf("failed to construct email message: %w", err)
		}

		var allRecipients []string
		allRecipients = append(allRecipients, toList...)
		allRecipients = append(allRecipients, ccList...)
		allRecipients = append(allRecipients, bccList...)

		if err := sendMailSMTP(ctx, host, port, user, password, secure, tlsMode, from, allRecipients, msgBytes); err != nil {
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
