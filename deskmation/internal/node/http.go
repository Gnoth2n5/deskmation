package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func PostJSON(ctx context.Context, endpoint string, payload interface{}, retry bool) (int, []byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	return postRequest(ctx, func() (*http.Request, error) {
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		request.Header.Set("Content-Type", "application/json")
		return request, nil
	}, retry)
}

func PostMultipart(ctx context.Context, endpoint string, fields map[string]string, fileField, path string, retry bool) (int, []byte, error) {
	return postRequest(ctx, func() (*http.Request, error) {
		return NewMultipartRequest(ctx, http.MethodPost, endpoint, fields, fileField, path)
	}, retry)
}

func NewMultipartRequest(ctx context.Context, method, endpoint string, fields map[string]string, fileField, path string) (*http.Request, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("Select a regular file to upload")
	}
	var buffer bytes.Buffer
	form := multipart.NewWriter(&buffer)
	for key, value := range fields {
		if err := form.WriteField(key, value); err != nil {
			file.Close()
			return nil, err
		}
	}
	if _, err := form.CreateFormFile(fileField, filepath.Base(path)); err != nil {
		file.Close()
		return nil, err
	}
	offset := buffer.Len()
	if err := form.Close(); err != nil {
		file.Close()
		return nil, err
	}
	data := buffer.Bytes()
	body := func(file *os.File) io.ReadCloser {
		return struct {
			io.Reader
			io.Closer
		}{
			io.MultiReader(bytes.NewReader(data[:offset]), contextReader{ctx: ctx, reader: file}, bytes.NewReader(data[offset:])), file,
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body(file))
	if err != nil {
		file.Close()
		return nil, err
	}
	request.ContentLength = int64(len(data)) + info.Size()
	request.Header.Set("Content-Type", form.FormDataContentType())
	// shortcut: Replays read the source file again, copy it first if it can change during upload.
	request.GetBody = func() (io.ReadCloser, error) {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		return body(file), nil
	}
	return request, nil
}

func postRequest(ctx context.Context, create func() (*http.Request, error), retry bool) (int, []byte, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	for attempt := 0; ; attempt++ {
		request, err := create()
		if err != nil {
			return 0, nil, err
		}
		response, err := client.Do(request)
		if request.Body != nil {
			request.Body.Close()
		}
		if err != nil {
			var addressError *url.Error
			if errors.As(err, &addressError) {
				err = addressError.Err
			}
			return 0, nil, err
		}
		data, readErr := io.ReadAll(io.LimitReader(response.Body, (8<<20)+1))
		response.Body.Close()
		if readErr != nil {
			return response.StatusCode, nil, readErr
		}
		if len(data) > 8<<20 {
			return response.StatusCode, nil, fmt.Errorf("Service response exceeds the 8 MiB limit")
		}
		if response.StatusCode != 429 || !retry || attempt >= 2 {
			return response.StatusCode, data, nil
		}
		delay, _ := strconv.Atoi(response.Header.Get("Retry-After"))
		var body struct {
			Parameters struct {
				RetryAfter int `json:"retry_after"`
			} `json:"parameters"`
		}
		_ = json.Unmarshal(data, &body)
		if body.Parameters.RetryAfter > delay {
			delay = body.Parameters.RetryAfter
		}
		if delay < 1 {
			delay = 1
		}
		select {
		case <-time.After(time.Duration(delay) * time.Second):
		case <-ctx.Done():
			return 0, nil, ctx.Err()
		}
	}
}
