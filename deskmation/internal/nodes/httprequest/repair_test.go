package httprequest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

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

func TestUploadReportsUnreadableFile(t *testing.T) {
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { count.Add(1); _, _ = w.Write([]byte(`{}`)) }))
	defer server.Close()
	_, err := (&HTTPRequestNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"url": server.URL, "sendBinary": true, "binaryFilePath": filepath.Join(t.TempDir(), "missing.txt")}}, nil)
	if err == nil || count.Load() != 0 {
		t.Fatal("an unreadable upload must fail before sending a request")
	}
}
