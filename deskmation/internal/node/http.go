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
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		reader, writer := io.Pipe()
		form := multipart.NewWriter(writer)
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, reader)
		if err != nil {
			file.Close()
			reader.Close()
			writer.Close()
			return nil, err
		}
		request.Header.Set("Content-Type", form.FormDataContentType())
		go func() {
			defer file.Close()
			var writeErr error
			for key, value := range fields {
				if err := form.WriteField(key, value); err != nil {
					writeErr = err
					break
				}
			}
			if writeErr == nil {
				part, err := form.CreateFormFile(fileField, filepath.Base(path))
				writeErr = err
				if err == nil {
					_, writeErr = CopyContext(ctx, part, file)
				}
			}
			closeErr := form.Close()
			if writeErr == nil {
				writeErr = closeErr
			}
			_ = writer.CloseWithError(writeErr)
		}()
		return request, nil
	}, retry)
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
