package emailtrigger

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"encoding/json"
	"fmt"
	imap "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	_ "github.com/emersion/go-message/charset"
	"github.com/emersion/go-message/mail"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const MaxMessageSize = 50 << 20

type Cursor = model.IMAPCursor

func ParseMessage(ctx context.Context, raw []byte) (item model.Item, err error) {
	if len(raw) > MaxMessageSize {
		return item, fmt.Errorf("Email exceeds the 50 MiB limit")
	}
	reader, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil {
		return item, err
	}
	defer reader.Close()
	created := []string{}
	defer func() {
		if err != nil {
			for _, path := range created {
				_ = os.Remove(path)
			}
		}
	}()
	subject, err := reader.Header.Subject()
	if err != nil {
		return item, err
	}
	messageID, err := reader.Header.MessageID()
	if err != nil && reader.Header.Get("Message-Id") != "" {
		return item, err
	}
	item = model.Item{JSON: map[string]interface{}{"subject": subject, "messageId": messageID, "text": "", "html": "", "date": reader.Header.Get("Date")}, Binary: map[string]model.BinaryData{}}
	for _, field := range []string{"From", "To", "Cc"} {
		addresses, parseErr := reader.Header.AddressList(field)
		if parseErr != nil && reader.Header.Get(field) != "" {
			return item, parseErr
		}
		list := []map[string]string{}
		for _, address := range addresses {
			list = append(list, map[string]string{"name": address.Name, "address": address.Address})
		}
		item.JSON[strings.ToLower(field)] = list
	}
	attachment := 0
	for {
		if err = ctx.Err(); err != nil {
			return item, err
		}
		part, partErr := reader.NextPart()
		if partErr == io.EOF {
			break
		}
		if partErr != nil {
			return item, partErr
		}
		switch header := part.Header.(type) {
		case *mail.InlineHeader:
			contentType, _, parseErr := header.ContentType()
			if parseErr != nil {
				return item, parseErr
			}
			data, readErr := io.ReadAll(io.LimitReader(part.Body, MaxMessageSize+1))
			if readErr != nil {
				return item, readErr
			}
			if len(data) > MaxMessageSize {
				return item, fmt.Errorf("Email text exceeds the size limit")
			}
			key := "text"
			if contentType == "text/html" {
				key = "html"
			}
			previous, _ := item.JSON[key].(string)
			item.JSON[key] = previous + string(data)
		case *mail.AttachmentHeader:
			name, parseErr := header.Filename()
			if parseErr != nil {
				return item, parseErr
			}
			name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
			if name == "" || name == "." || name == ".." {
				name = "attachment.bin"
			}
			file, createErr := os.CreateTemp(model.GetBinaryTempDir(), "mail-*")
			if createErr != nil {
				return item, createErr
			}
			created = append(created, file.Name())
			count, copyErr := node.CopyContext(ctx, file, io.LimitReader(part.Body, MaxMessageSize+1))
			closeErr := file.Close()
			if copyErr != nil {
				return item, copyErr
			}
			if closeErr != nil {
				return item, closeErr
			}
			if count > MaxMessageSize {
				return item, fmt.Errorf("Email attachment exceeds the size limit")
			}
			contentType, _, parseErr := header.ContentType()
			if parseErr != nil {
				return item, parseErr
			}
			if err := model.TrackBinaryFile(file.Name()); err != nil {
				return item, err
			}
			item.Binary[fmt.Sprintf("attachment_%d", attachment)] = model.BinaryData{FileName: name, FilePath: file.Name(), FileSize: count, MimeType: contentType, Temporary: true}
			attachment++
		}
	}
	return item, nil
}

func Poll(ctx context.Context, current model.Node, credential map[string]interface{}, cursor Cursor, deliver func(Cursor, model.Item) error) (Cursor, error) {
	host, _ := credential["host"].(string)
	user, _ := credential["user"].(string)
	password, _ := credential["password"].(string)
	mode, _ := credential["tlsMode"].(string)
	if mode == "" {
		mode = "tls"
	}
	port := node.ToInt(credential["port"], 993)
	mailbox, _ := current.Parameters["mailbox"].(string)
	if mailbox == "" {
		mailbox = "INBOX"
	}
	if host == "" || user == "" || password == "" || port < 1 || port > 65535 {
		return cursor, fmt.Errorf("Configure the IMAP host, port, username, and password")
	}
	if mode != "tls" && mode != "starttls" && mode != "none" {
		return cursor, fmt.Errorf("Select a supported IMAP connection mode")
	}
	identity, _ := json.Marshal([]interface{}{host, port, user, mailbox, mode})
	signature := fmt.Sprintf("%x", sha256.Sum256(identity))
	if cursor.Identity != signature {
		cursor = Cursor{Identity: signature}
	}
	conn, err := (&net.Dialer{Timeout: 15 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(host, fmt.Sprint(port)))
	if err != nil {
		return cursor, err
	}
	defer conn.Close()
	if mode == "none" {
		remote, _, _ := net.SplitHostPort(conn.RemoteAddr().String())
		ip := net.ParseIP(remote)
		if ip == nil || !ip.IsLoopback() {
			return cursor, fmt.Errorf("Unencrypted IMAP is available only on loopback. Select TLS or STARTTLS")
		}
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	var client *imapclient.Client
	options := &imapclient.Options{TLSConfig: tlsConfig}
	if mode == "tls" {
		secure := tls.Client(conn, tlsConfig)
		if err := secure.HandshakeContext(ctx); err != nil {
			return cursor, err
		}
		client = imapclient.New(secure, options)
	} else if mode == "starttls" {
		client, err = imapclient.NewStartTLS(conn, options)
		if err != nil {
			return cursor, err
		}
	} else {
		client = imapclient.New(conn, options)
	}
	defer client.Close()
	if err := client.Login(user, password).Wait(); err != nil {
		return cursor, fmt.Errorf("IMAP sign-in failed: %w", err)
	}
	selected, err := client.Select(mailbox, nil).Wait()
	if err != nil {
		return cursor, err
	}
	if cursor.UIDValidity != selected.UIDValidity {
		cursor.UIDValidity = selected.UIDValidity
		cursor.UID = 0
	}
	if cursor.UID == math.MaxUint32 {
		return cursor, nil
	}
	set := imap.UIDSet{}
	set.AddRange(imap.UID(cursor.UID+1), 0)
	search, err := client.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{set}, NotFlag: []imap.Flag{imap.FlagSeen}}, nil).Wait()
	if err != nil {
		return cursor, err
	}
	uids := search.AllUIDs()
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	if len(uids) > 10 {
		uids = uids[:10]
	}
	for _, uid := range uids {
		if err := ctx.Err(); err != nil {
			return cursor, err
		}
		_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
		command := client.Fetch(imap.UIDSetNum(uid), &imap.FetchOptions{UID: true, RFC822Size: true, BodySection: []*imap.FetchItemBodySection{{Peek: true, Partial: &imap.SectionPartial{Size: MaxMessageSize + 1}}}})
		var raw []byte
		for message := command.Next(); message != nil; message = command.Next() {
			for data := message.Next(); data != nil; data = message.Next() {
				switch part := data.(type) {
				case imapclient.FetchItemDataRFC822Size:
					if part.Size > MaxMessageSize {
						client.Close()
						return cursor, fmt.Errorf("Email exceeds the 50 MiB limit")
					}
				case imapclient.FetchItemDataBodySection:
					if part.Literal == nil {
						continue
					}
					raw, err = io.ReadAll(io.LimitReader(part.Literal, MaxMessageSize+1))
					if err != nil || len(raw) > MaxMessageSize {
						client.Close()
						if err != nil {
							return cursor, err
						}
						return cursor, fmt.Errorf("Email exceeds the 50 MiB limit")
					}
				}
			}
		}
		if err := command.Close(); err != nil {
			return cursor, err
		}
		if len(raw) == 0 {
			return cursor, fmt.Errorf("The email body is unavailable")
		}
		item, err := ParseMessage(ctx, raw)
		if err != nil {
			return cursor, err
		}
		item.JSON["uid"] = uint32(uid)
		item.JSON["mailbox"] = mailbox
		next := cursor
		next.UID = uint32(uid)
		_ = conn.SetDeadline(time.Time{})
		if err := deliver(next, item); err != nil {
			return cursor, err
		}
		cursor = next
		_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
		if mark, _ := current.Parameters["markAsRead"].(bool); mark {
			if err := client.Store(imap.UIDSetNum(uid), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagSeen}, Silent: true}, nil).Close(); err != nil {
				return cursor, err
			}
		}
	}
	return cursor, nil
}
