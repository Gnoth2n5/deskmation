package httprequest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestEachItemPagination(t *testing.T) {
	var count atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		next := ""
		if r.URL.Query().Get("page") == "" {
			next = server.URL + r.URL.Path + "?page=2"
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"items": []interface{}{map[string]interface{}{"path": r.URL.Path}}, "next_page_url": next})
	}))
	defer server.Close()
	input := []model.Item{{JSON: map[string]interface{}{"id": "one"}}, {JSON: map[string]interface{}{"id": "two"}}}
	output, err := (&HTTPRequestNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"url": server.URL + "/{{ $json.id }}", "executeMode": "eachItem", "paginate": true}}, input)
	if err != nil || count.Load() != 4 || len(output[0]) != 4 {
		t.Fatalf("expected two pages per item: requests=%d, output=%+v, error=%v", count.Load(), output, err)
	}
}

func BenchmarkBinaryUpload(b *testing.B) {
	for _, size := range []int64{1 << 20, 16 << 20} {
		b.Run(fmt.Sprintf("%dMiB", size>>20), func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "upload.bin")
			file, err := os.Create(path)
			if err != nil {
				b.Fatal(err)
			}
			if err := file.Truncate(size); err != nil {
				b.Fatal(err)
			}
			if err := file.Close(); err != nil {
				b.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()
			current := &model.Node{Parameters: map[string]interface{}{"url": server.URL, "method": "POST", "sendBinary": true, "binaryFilePath": path}}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := (&HTTPRequestNode{}).Execute(context.Background(), nil, current, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestUploadReportsUnreadableFile(t *testing.T) {
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { count.Add(1); _, _ = w.Write([]byte(`{}`)) }))
	defer server.Close()
	_, err := (&HTTPRequestNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"url": server.URL, "sendBinary": true, "binaryFilePath": filepath.Join(t.TempDir(), "missing.txt")}}, nil)
	if err == nil || count.Load() != 0 {
		t.Fatal("an unreadable upload must fail before sending a request")
	}
}

func TestBinaryUploadReplay(t *testing.T) {
	for _, mode := range []string{"retry", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			payload := strings.Repeat("upload data\n", 3000)
			path := filepath.Join(t.TempDir(), "document.bin")
			if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
				t.Fatal(err)
			}
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count := calls.Add(1)
				if r.ContentLength <= int64(len(payload)) || len(r.TransferEncoding) != 0 || r.Method != "POST" || r.Header.Get("X-Test") != "preserved" {
					t.Error("Upload metadata must remain valid on every request")
				}
				reader, err := r.MultipartReader()
				if err != nil {
					t.Error(err)
					http.Error(w, "Invalid multipart body", 400)
					return
				}
				part, err := reader.NextPart()
				if err != nil {
					t.Error(err)
					http.Error(w, "Missing file", 400)
					return
				}
				data, err := io.ReadAll(part)
				part.Close()
				if err != nil || string(data) != payload || part.FileName() != "document.bin" || part.FormName() != "attachment" {
					t.Error("Every request must contain the complete file")
				}
				if count == 1 {
					if mode == "retry" {
						http.Error(w, "Retry", 500)
					} else {
						http.Redirect(w, r, "/destination", http.StatusTemporaryRedirect)
					}
					return
				}
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()
			current := &model.Node{Parameters: map[string]interface{}{
				"url": server.URL, "method": "POST", "sendBinary": true,
				"binaryUploadField": "attachment", "binaryFilePath": path,
				"retryOnFail": true, "maxRetries": 1, "retryDelayMs": float64(1),
				"headerParameters": []interface{}{map[string]interface{}{"name": "X-Test", "value": "preserved"}},
			}}
			if _, err := (&HTTPRequestNode{}).Execute(context.Background(), nil, current, nil); err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 2 {
				t.Fatalf("Expected two complete requests, got %d", calls.Load())
			}
		})
	}
}

func TestBinaryUploadCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upload.bin")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(32 << 20); err != nil {
		t.Fatal(err)
	}
	file.Close()
	started, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer server.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := (&HTTPRequestNode{}).Execute(ctx, nil, &model.Node{Parameters: map[string]interface{}{
			"url": server.URL, "method": "POST", "sendBinary": true, "binaryFilePath": path,
		}}, nil)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("Upload did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Expected a cancelled upload: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("The upload did not stop")
	}
}
