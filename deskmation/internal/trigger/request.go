package trigger

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type requestRawKey struct{}

func parseRequest(r *http.Request, w http.ResponseWriter) (interface{}, map[string]model.BinaryData, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	binary := map[string]model.BinaryData{}
	if kind == "multipart/form-data" {
		reader, err := r.MultipartReader()
		if err != nil {
			return nil, nil, err
		}
		fields := map[string]interface{}{}
		created := []string{}
		good := false
		defer func() {
			if !good {
				for _, path := range created {
					os.Remove(path)
					os.Remove(path + model.OwnedBinarySuffix)
				}
			}
		}()
		for count := 0; ; count++ {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, nil, err
			}
			if count >= 100 {
				return nil, nil, fmt.Errorf("Use at most 100 multipart fields")
			}
			name := part.FormName()
			if name == "" {
				return nil, nil, fmt.Errorf("Each multipart field needs a name")
			}
			if part.FileName() == "" {
				data, err := io.ReadAll(io.LimitReader(part, 1<<20+1))
				part.Close()
				if err != nil || len(data) > 1<<20 {
					return nil, nil, fmt.Errorf("A form field exceeds 1 MiB")
				}
				appendField(fields, name, string(data))
				continue
			}
			file, err := os.CreateTemp(model.GetBinaryTempDir(), "webhook-*")
			if err != nil {
				return nil, nil, err
			}
			created = append(created, file.Name())
			size, copyErr := node.CopyContext(r.Context(), file, part)
			closeErr := file.Close()
			part.Close()
			if copyErr != nil {
				return nil, nil, copyErr
			}
			if closeErr != nil {
				return nil, nil, closeErr
			}
			if err := model.TrackBinaryFile(file.Name()); err != nil {
				return nil, nil, err
			}
			key := name
			for suffix := 2; ; suffix++ {
				if _, exists := binary[key]; !exists {
					break
				}
				key = fmt.Sprintf("%s_%d", name, suffix)
			}
			binary[key] = model.BinaryData{FileName: filepath.Base(part.FileName()), FilePath: file.Name(), FileSize: size, MimeType: part.Header.Get("Content-Type"), Temporary: true}
		}
		good = true
		return fields, binary, nil
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, nil, err
	}
	*r = *r.WithContext(context.WithValue(r.Context(), requestRawKey{}, data))
	if kind == "application/x-www-form-urlencoded" {
		r.Body = io.NopCloser(strings.NewReader(string(data)))
		if err := r.ParseForm(); err != nil {
			return nil, nil, err
		}
		return flatten(r.PostForm), binary, nil
	}
	var body interface{} = map[string]interface{}{}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &body); err != nil {
			body = string(data)
		}
	}
	return body, binary, nil
}
func appendField(fields map[string]interface{}, name, value string) {
	if old, exists := fields[name]; exists {
		if values, ok := old.([]interface{}); ok {
			fields[name] = append(values, value)
		} else {
			fields[name] = []interface{}{old, value}
		}
	} else {
		fields[name] = value
	}
}

func matchRoute(pattern, path string) (map[string]interface{}, bool) {
	a, b := strings.Split(strings.Trim(pattern, "/"), "/"), strings.Split(strings.Trim(path, "/"), "/")
	if len(a) != len(b) {
		return nil, false
	}
	params := map[string]interface{}{}
	for i, segment := range a {
		if strings.HasPrefix(segment, ":") && len(segment) > 1 {
			params[segment[1:]] = b[i]
		} else if segment != b[i] {
			return nil, false
		}
	}
	return params, true
}

func sendReply(w http.ResponseWriter, r *http.Request, reply model.WebhookReply) error {
	if reply.Status < 200 || reply.Status > 599 {
		return fmt.Errorf("Use a response status from 200 to 599")
	}
	for key, value := range reply.Headers {
		if strings.ContainsAny(key+value, "\r\n") {
			return fmt.Errorf("Response headers contain invalid characters")
		}
	}
	var file *os.File
	var err error
	if reply.Mode == "binary" {
		file, err = os.Open(reply.Binary.FilePath)
		if err != nil {
			return fmt.Errorf("The response file is unavailable")
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("The response file must be a regular file")
		}
		w.Header().Set("Content-Type", reply.Binary.MimeType)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": reply.Binary.FileName}))
	} else if reply.Mode == "text" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	} else if reply.Mode == "json" || reply.Mode == "" {
		w.Header().Set("Content-Type", "application/json")
	} else {
		return fmt.Errorf("Select JSON, text, or binary response")
	}
	for key, value := range reply.Headers {
		w.Header().Set(key, value)
	}
	w.WriteHeader(reply.Status)
	if r.Method == "HEAD" || reply.Status == 204 || reply.Status == 304 {
		return nil
	}
	if file != nil {
		_, err = node.CopyContext(r.Context(), w, file)
		return err
	}
	if reply.Mode == "text" {
		_, err = fmt.Fprint(w, reply.Body)
		return err
	}
	return json.NewEncoder(w).Encode(reply.Body)
}
