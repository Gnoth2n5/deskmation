package trigger

import (
	"context"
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
	manager := NewManager(core.NewEngine(nodes.DefaultRegistry()), store, "")
	wf := &model.Workflow{ID: "test", Active: true, Nodes: []model.Node{{ID: "trigger", Type: "deskmation.webhookTrigger", Parameters: map[string]interface{}{"path": "test", "httpMethod": "PATCH", "authentication": "header", "name": "X-Test-Key", "value": "sample", "rawBody": true, "responseMode": "custom", "responseBody": `{"received":"{{ $json.body }}"}`, "responseHeaders": `{"X-Test":"completed"}`, "responseCode": 201}}}}
	if err := store.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("PATCH", "/webhook/test", strings.NewReader("sample body"))
	rejected := httptest.NewRecorder()
	manager.handleWebhook(false).ServeHTTP(rejected, request)
	if rejected.Code != 401 {
		t.Fatalf("unexpected status: %d", rejected.Code)
	}
	request = httptest.NewRequest("PATCH", "/webhook/test", strings.NewReader("sample body"))
	request.Header.Set("X-Test-Key", "sample")
	response := httptest.NewRecorder()
	manager.handleWebhook(false).ServeHTTP(response, request)
	if response.Code != 201 || response.Header().Get("X-Test") != "completed" || !strings.Contains(response.Body.String(), "sample body") {
		t.Fatalf("incorrect custom response: %d, %s", response.Code, response.Body)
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
	manager := NewManager(nil, nil, "")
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
	manager := NewManager(core.NewEngine(nodes.DefaultRegistry()), store, "")
	done := make(chan struct{})
	go func() { manager.ReloadWorkflows(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("invalid schedule blocked reload")
	}
}
