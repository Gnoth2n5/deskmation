package trigger

import (
	"context"
	"database/sql"
	"deskmation/internal/execution"
	"encoding/json"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"github.com/fsnotify/fsnotify"
)

func TestWebhookAuthenticationAndCustomResponse(t *testing.T) {
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	manager := NewManager(execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store), store, "")
	wf := &model.Workflow{ID: "test", Active: true, Nodes: []model.Node{{ID: "trigger", Type: "deskmation.webhookTrigger", Parameters: map[string]interface{}{"path": "test", "httpMethod": "PATCH", "authentication": "header", "name": "X-Test-Key", "value": "sample", "rawBody": true, "responseMode": "custom", "responseBody": `{"received":"{{ $json.body }}"}`, "responseHeaders": `{"X-Test":"completed"}`, "responseCode": 201}}}}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("PATCH", "/webhook/test", strings.NewReader("sample body"))
	rejected := httptest.NewRecorder()
	manager.webhooks.handleWebhook(false).ServeHTTP(rejected, request)
	if rejected.Code != 401 {
		t.Fatalf("unexpected status: %d", rejected.Code)
	}
	request = httptest.NewRequest("PATCH", "/webhook/test", strings.NewReader("sample body"))
	request.Header.Set("X-Test-Key", "sample")
	response := httptest.NewRecorder()
	manager.webhooks.handleWebhook(false).ServeHTTP(response, request)
	if response.Code != 201 || response.Header().Get("X-Test") != "completed" || !strings.Contains(response.Body.String(), "sample body") {
		t.Fatalf("incorrect custom response: %d, %s", response.Code, response.Body)
	}
}

func TestTextWebhookIgnoresInactiveJSONBody(t *testing.T) {
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "text.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	manager := NewManager(execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store), store, "")
	defer manager.Stop(context.Background())
	workflow := &model.Workflow{ID: "text", Active: true, Nodes: []model.Node{{ID: "trigger", Type: "deskmation.webhookTrigger", Parameters: map[string]interface{}{"path": "text", "httpMethod": "POST", "responseMode": "custom", "responseType": "text", "responseText": "hello", "responseBody": "{{ missingValue() }}", "responseHeaders": "{}"}}}}
	if err := store.SaveWorkflow(workflow); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	manager.webhooks.handleWebhook(false).ServeHTTP(response, httptest.NewRequest("POST", "/webhook/text", strings.NewReader(`{}`)))
	if response.Code != 200 || response.Body.String() != "hello" {
		t.Fatalf("Incorrect text response: %d, %s", response.Code, response.Body)
	}
}

func TestWebhookReportsHistoryFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	store, err := storage.NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	wf := &model.Workflow{ID: "test", Name: "Test", Active: true, Nodes: []model.Node{{ID: "trigger", Type: "deskmation.webhookTrigger", Parameters: map[string]interface{}{"path": "test", "httpMethod": "POST"}}}}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	tx, err := other.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("UPDATE workflows SET name = name"); err != nil {
		t.Fatal(err)
	}
	manager := NewManager(execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store), store, "")
	defer manager.Stop(context.Background())
	var notification string
	manager.SetNotifier(func(title, message string) { notification = title + " " + message })
	response := httptest.NewRecorder()
	manager.webhooks.handleWebhook(false).ServeHTTP(response, httptest.NewRequest("POST", "/webhook/test", strings.NewReader(`{}`)))
	var body struct {
		Status string `json:"status"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != 500 || body.Status != "error" || !strings.Contains(body.Error, "history could not be started") {
		t.Fatalf("Report the history start error: %d, %+v", response.Code, body)
	}
	if !strings.Contains(notification, "history could not be started") {
		t.Fatal("The notification must report the history error")
	}
}

func TestWebhookUsesLocalDefault(t *testing.T) {
	manager := NewManager(execution.NewService(nil, nil), nil, "")
	defer manager.Stop(context.Background())
	host, port, err := net.SplitHostPort(manager.webhooks.webhookAddr)
	if err != nil || host != "127.0.0.1" || port != "5679" {
		t.Fatalf("Expected the local default address: %s", manager.webhooks.webhookAddr)
	}
	manager.webhooks.webhookAddr = net.JoinHostPort(host, "0")
	if err := manager.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	host, _, err = net.SplitHostPort(manager.webhooks.server.Addr)
	if err != nil || host != "127.0.0.1" {
		t.Fatalf("The server must listen on loopback: %s", manager.webhooks.server.Addr)
	}
	if manager.webhooks.server.ReadHeaderTimeout == 0 || manager.webhooks.server.ReadTimeout == 0 {
		t.Fatal("The server must limit request read time")
	}
	explicit := NewManager(execution.NewService(nil, nil), nil, "0.0.0.0:9090")
	defer explicit.Stop(context.Background())
	if explicit.webhooks.webhookAddr != "0.0.0.0:9090" {
		t.Fatal("Keep an explicit webhook address")
	}
}

func TestWebhookStartReportsAddressError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	manager := NewManager(execution.NewService(nil, nil), nil, listener.Addr().String())
	defer manager.Stop(context.Background())
	if err := manager.Start(context.Background()); err == nil {
		t.Fatal("An occupied address must return a startup error")
	}
}

func TestRecursiveFileListener(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	ignored := filepath.Join(root, "ignored")
	for _, path := range []string{nested, ignored} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	parameters := map[string]interface{}{"recursive": true, "maxDepth": 2, "ignorePatterns": "ignored"}
	if err := watchFolders(watcher, root, root, parameters); err != nil {
		t.Fatal(err)
	}
	if len(watcher.WatchList()) != 2 {
		t.Fatalf("unexpected watched folders: %v", watcher.WatchList())
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	manager := NewManager(execution.NewService(nil, nil), nil, "")
	wf := &model.Workflow{Nodes: []model.Node{{ID: "trigger", Parameters: parameters}}}
	items := make(chan []model.Item, 1)
	go manager.runFileWatcher(ctx, watcher, wf, "trigger", root, "create,write", "", 10, func(data []model.Item) {
		select {
		case items <- data:
		default:
		}
	})
	path := filepath.Join(nested, "sample.txt")
	if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case data := <-items:
		if data[0].JSON["filePath"] != path {
			t.Fatalf("incorrect file event: %+v", data)
		}
	case <-ctx.Done():
		t.Fatal("nested event did not arrive")
	}
}

func TestInvalidScheduleDoesNotBlockReload(t *testing.T) {
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	wf := &model.Workflow{ID: "invalid-schedule", Active: true, Nodes: []model.Node{{ID: "schedule", Type: "deskmation.scheduleTrigger", Parameters: map[string]interface{}{"rule": "customCron", "cronExpression": "invalid"}}}}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	manager := NewManager(execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store), store, "")
	done := make(chan struct{})
	go func() { manager.ReloadWorkflows(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("invalid schedule blocked reload")
	}
}
