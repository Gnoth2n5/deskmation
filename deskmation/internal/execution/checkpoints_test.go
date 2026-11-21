package execution

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func executionStore(t *testing.T) (*storage.Storage, *Service) {
	t.Helper()
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "executions.db"))
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(core.NewEngine(nodes.DefaultRegistry()), store)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = service.Stop(ctx)
		_ = store.Close()
	})
	return store, service
}

func awaitStatus(t *testing.T, store *storage.Storage, id, status string) *model.ExecutionResult {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		result, err := store.GetExecution(id)
		if err != nil {
			t.Fatal(err)
		}
		if result.Status == status {
			return result
		}
		if result.Status == "error" {
			t.Fatalf("Execution failed: %s", result.Error)
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("Execution did not reach %s", status)
	return nil
}

func TestTimerResumesAfterStorageAndServiceRestart(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); _, _ = w.Write([]byte(`{"value":7}`)) }))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "restart.db")
	store, err := storage.NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(core.NewEngine(nodes.DefaultRegistry()), store)
	wf := &model.Workflow{ID: "restart", Nodes: []model.Node{
		{ID: "source", Name: "Source", Type: "deskmation.httpRequest", Parameters: map[string]interface{}{"url": server.URL, "method": "GET"}},
		{ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"amount": 5, "unit": "milliseconds"}},
		{ID: "done", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$('Source').item.json.data.value}};`}},
	}, Connections: model.Connections{"source": {"main": {{{Node: "wait"}}}}, "wait": {"main": {{{Node: "done"}}}}}}
	result, err := service.RunWorkflow(wf)
	if err != nil || result.Status != "waiting" {
		t.Fatalf("Pause: %v %s", err, result.Error)
	}
	if err := service.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	service = NewService(core.NewEngine(nodes.DefaultRegistry()), store)
	defer service.Stop(context.Background())
	if err := service.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	finished := awaitStatus(t, store, result.ExecutionID, "success")
	if calls.Load() != 1 || fmt.Sprint(finished.NodeResults["done"].Data[0][0].JSON["value"]) != "7" {
		t.Fatal("Restart repeated an HTTP action or lost its data")
	}
}

func TestChildWaitResumesParentWithLinkedInput(t *testing.T) {
	store, service := executionStore(t)
	child := &model.Workflow{ID: "child", Nodes: []model.Node{
		{ID: "input", Name: "Input", Type: "deskmation.workflowInputTrigger"},
		{ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"mode": "webhook"}},
		{ID: "done", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$('Input').item.json.value}};`}},
	}, Connections: model.Connections{"input": {"main": {{{Node: "wait"}}}}, "wait": {"main": {{{Node: "done"}}}}}}
	if err := store.SaveWorkflow(child); err != nil {
		t.Fatal(err)
	}
	parent := &model.Workflow{ID: "parent", Nodes: []model.Node{
		{ID: "source", Name: "Source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [{json:{value:42}}];`}},
		{ID: "call", Type: "deskmation.executeWorkflow", Parameters: map[string]interface{}{"workflowId": "child"}},
		{ID: "done", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$json.value,source:$('Source').item.json.value}};`}},
	}, Connections: model.Connections{"source": {"main": {{{Node: "call"}}}}, "call": {"main": {{{Node: "done"}}}}}}
	result, err := service.RunWorkflow(parent)
	if err != nil || result.Status != "waiting" {
		t.Fatalf("Parent pause: %v %s", err, result.Error)
	}
	childID := result.Checkpoint.Wait.ChildExecutionID
	pending, err := store.GetExecution(childID)
	if err != nil {
		t.Fatal(err)
	}
	token := pending.Checkpoint.Wait.Token
	resumed, err := service.ResumeWithToken(context.Background(), token, []model.Item{{JSON: map[string]interface{}{"accepted": true}}})
	if err != nil || resumed.Status != "success" {
		t.Fatalf("Child resume: %v %s", err, resumed.Error)
	}
	if _, err := service.ResumeWithToken(context.Background(), token, nil); err == nil {
		t.Fatal("A used resume link must not run again")
	}
	if err := service.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	finished := awaitStatus(t, store, result.ExecutionID, "success")
	item := finished.NodeResults["done"].Data[0][0]
	if fmt.Sprint(item.JSON["value"]) != "42" || fmt.Sprint(item.JSON["source"]) != "42" {
		t.Fatal("The parent lost item links across the child")
	}
	if finished.NodeResults["call"].SubExecutionID != childID {
		t.Fatal("Resume started another child execution")
	}
}

func TestCancelKeepsWaitingHistoryAndCancelsChild(t *testing.T) {
	store, service := executionStore(t)
	child := &model.Workflow{ID: "child", Nodes: []model.Node{{ID: "input", Type: "deskmation.workflowInputTrigger"}, {ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"mode": "webhook"}}}, Connections: model.Connections{"input": {"main": {{{Node: "wait"}}}}}}
	if err := store.SaveWorkflow(child); err != nil {
		t.Fatal(err)
	}
	parent := &model.Workflow{ID: "parent", Nodes: []model.Node{{ID: "call", Type: "deskmation.executeWorkflow", Parameters: map[string]interface{}{"workflowId": "child"}}}}
	result, err := service.RunNode(model.NodeExecutionRequest{Workflow: parent, NodeID: "call", InputData: []model.Item{{JSON: map[string]interface{}{"value": 1}}}})
	if err != nil || result.Status != "waiting" {
		t.Fatalf("Pause: %v", err)
	}
	childID := result.Checkpoint.Wait.ChildExecutionID
	if err := service.CancelExecution(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{result.ExecutionID, childID} {
		saved, err := store.GetExecution(id)
		if err != nil || saved.Status != "cancelled" || saved.Checkpoint != nil {
			t.Fatalf("Cancel %s: %v", id, err)
		}
	}
}
