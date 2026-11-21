package httprequest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"deskmation/internal/model"
)

func TestHTTPRequest_GetSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message": "hello world"}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_1",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":    ts.URL,
			"method": "GET",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 output item, got %+v", res)
	}

	statusCode := res[0][0].JSON["statusCode"]
	if statusCode != 200 {
		t.Errorf("Expected status 200, got %v", statusCode)
	}
}

func TestHTTPRequest_WithBearerCredential(t *testing.T) {
	var capturedAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "authed"}`))
	}))
	defer ts.Close()

	execCtx := model.NewExecutionContext(&model.Workflow{})
	execCtx.SetCredential("my_token_id", map[string]interface{}{
		"token": "secret_jwt_token",
	})

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_auth",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":    ts.URL,
			"method": "GET",
		},
		Credentials: map[string]string{
			"httpBearerAuth": "my_token_id",
		},
	}

	_, err := n.Execute(context.Background(), execCtx, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if capturedAuth != "Bearer secret_jwt_token" {
		t.Errorf("Expected 'Bearer secret_jwt_token', got '%s'", capturedAuth)
	}
}

func TestHTTPRequest_RetryPolicy(t *testing.T) {
	var attempts int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attempts, 1)
		if count < 3 {
			w.WriteHeader(http.StatusBadGateway) // 502
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success": true}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_retry",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":          ts.URL,
			"method":       "GET",
			"retryOnFail":  true,
			"maxRetries":   3,
			"retryDelayMs": 10,
		},
	}

	execCtx := model.NewExecutionContext(&model.Workflow{})
	res, err := n.Execute(context.Background(), execCtx, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if atomic.LoadInt32(&attempts) != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}

	if res[0][0].JSON["statusCode"] != 200 {
		t.Errorf("Expected final status 200, got %v", res[0][0].JSON["statusCode"])
	}
}

func TestHTTPRequest_WithExpressions(t *testing.T) {
	var requestedPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok": true}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_expr",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":    ts.URL + "/users/{{ $json.userId }}/details",
			"method": "GET",
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"userId": 456}},
	}

	execCtx := model.NewExecutionContext(&model.Workflow{})
	_, err := n.Execute(context.Background(), execCtx, nodeConfig, inputItems)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if requestedPath != "/users/456/details" {
		t.Errorf("Expected requested path '/users/456/details', got '%s'", requestedPath)
	}
}

func TestHTTPRequest_WithFixedCollectionQueryAndHeaders(t *testing.T) {
	var capturedHeader string
	var capturedQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedHeader = r.Header.Get("X-App-Env")
		capturedQuery = r.URL.Query().Get("role")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok": true}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_fixed_collection",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":    ts.URL,
			"method": "GET",
			"queryParameters": []interface{}{
				map[string]interface{}{"name": "role", "value": "{{ $json.userRole.toLowerCase() }}"},
			},
			"headerParameters": []interface{}{
				map[string]interface{}{"name": "X-App-Env", "value": "production"},
			},
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"userRole": "ADMINISTRATOR"}},
	}

	execCtx := model.NewExecutionContext(&model.Workflow{})
	_, err := n.Execute(context.Background(), execCtx, nodeConfig, inputItems)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if capturedHeader != "production" {
		t.Errorf("Expected header 'production', got '%s'", capturedHeader)
	}
	if capturedQuery != "administrator" {
		t.Errorf("Expected query 'administrator', got '%s'", capturedQuery)
	}
}

func TestHTTPRequest_WorkerPoolItemLooping(t *testing.T) {
	var requestedIDs []string
	var mu sync.Mutex

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		mu.Lock()
		requestedIDs = append(requestedIDs, id)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"item_id": "` + id + `"}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_worker_pool",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":         ts.URL + "?id={{ $json.id }}",
			"method":      "GET",
			"executeMode": "eachItem",
			"concurrency": 3,
		},
	}

	inputItems := []model.Item{
		{JSON: map[string]interface{}{"id": "item_1"}},
		{JSON: map[string]interface{}{"id": "item_2"}},
		{JSON: map[string]interface{}{"id": "item_3"}},
		{JSON: map[string]interface{}{"id": "item_4"}},
		{JSON: map[string]interface{}{"id": "item_5"}},
	}

	execCtx := model.NewExecutionContext(&model.Workflow{})
	res, err := n.Execute(context.Background(), execCtx, nodeConfig, inputItems)
	if err != nil {
		t.Fatalf("Execute with worker pool failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 5 {
		t.Fatalf("Expected 5 output items, got %d", len(res[0]))
	}

	// Verify order preservation
	for i := 0; i < 5; i++ {
		expectedID := fmt.Sprintf("item_%d", i+1)
		dataMap := res[0][i].JSON["data"].(map[string]interface{})
		if dataMap["item_id"] != expectedID {
			t.Errorf("Item %d: expected %s, got %v", i, expectedID, dataMap["item_id"])
		}
	}
}

func TestHTTPRequest_AutoPagination(t *testing.T) {
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/page2" {
			_, _ = w.Write([]byte(`{
				"data": [{"id": 3}, {"id": 4}],
				"next_page_url": ""
			}`))
			return
		}
		// Page 1
		_, _ = w.Write([]byte(`{
			"data": [{"id": 1}, {"id": 2}],
			"next_page_url": "` + ts.URL + `/page2"
		}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_pagination",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":         ts.URL + "/page1",
			"method":      "GET",
			"paginate":    true,
			"nextUrlPath": "data.next_page_url",
			"maxPages":    5,
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Execute paginated failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 4 {
		t.Fatalf("Expected 4 aggregated items across 2 pages, got %d", len(res[0]))
	}

	for i := 0; i < 4; i++ {
		idVal := res[0][i].JSON["id"]
		if idVal != float64(i+1) && idVal != int64(i+1) && idVal != (i+1) {
			t.Errorf("Item %d: expected id %d, got %v", i, i+1, idVal)
		}
	}
}

func TestHTTPRequest_BinaryDownload(t *testing.T) {
	fakePdfContent := []byte("%PDF-1.4 Fake PDF Content for Binary Test")
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="invoice_2026.pdf"`)
		_, _ = w.Write(fakePdfContent)
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_download",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":            ts.URL + "/download",
			"method":         "GET",
			"responseFormat": "file",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Binary download failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 item, got %+v", res)
	}

	item := res[0][0]
	binData, ok := item.Binary["data"]
	if !ok {
		t.Fatalf("Binary data not populated: %+v", item)
	}

	if binData.FileName != "invoice_2026.pdf" {
		t.Errorf("Expected filename invoice_2026.pdf, got %s", binData.FileName)
	}
	if binData.FileSize != int64(len(fakePdfContent)) {
		t.Errorf("Expected size %d, got %d", len(fakePdfContent), binData.FileSize)
	}

	savedBytes, err := os.ReadFile(binData.FilePath)
	if err != nil || string(savedBytes) != string(fakePdfContent) {
		t.Errorf("Downloaded file content mismatch: %v", err)
	}
	_ = os.Remove(binData.FilePath)
}

func TestHTTPRequest_BinaryUploadMultipart(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "http_upload_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	filePath := filepath.Join(tempDir, "document.txt")
	testPayload := []byte("Sample text file for multipart upload")
	if err := os.WriteFile(filePath, testPayload, 0644); err != nil {
		t.Fatal(err)
	}

	var uploadedFileName string
	var uploadedContent string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("attachment")
		if err != nil {
			http.Error(w, "missing attachment: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()
		uploadedFileName = header.Filename
		contentBytes, _ := io.ReadAll(file)
		uploadedContent = string(contentBytes)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"uploaded": true}`))
	}))
	defer ts.Close()

	n := &HTTPRequestNode{}
	nodeConfig := &model.Node{
		ID:   "http_upload",
		Type: "deskmation.httpRequest",
		Parameters: map[string]interface{}{
			"url":               ts.URL,
			"method":            "POST",
			"sendBinary":        true,
			"binaryUploadField": "attachment",
			"binaryFilePath":    filePath,
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeConfig, nil)
	if err != nil {
		t.Fatalf("Multipart upload failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 response item, got %+v", res)
	}

	if uploadedFileName != "document.txt" {
		t.Errorf("Expected filename document.txt, got %s", uploadedFileName)
	}
	if uploadedContent != string(testPayload) {
		t.Errorf("Expected content '%s', got '%s'", string(testPayload), uploadedContent)
	}
}
