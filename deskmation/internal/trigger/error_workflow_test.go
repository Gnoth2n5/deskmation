package trigger

import (
	"bytes"
	"context"
	"deskmation/internal/core"
	"deskmation/internal/execution"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"deskmation/internal/vault"
	"fmt"
	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/backend/memory"
	"github.com/emersion/go-imap/server"
	"net"
	"path/filepath"
	"testing"
	"time"
)

func TestAutomaticFailureRunsSelectedErrorWorkflow(t *testing.T) {
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := &model.Workflow{ID: "handler", Nodes: []model.Node{{ID: "error", Type: "deskmation.errorTrigger"}, {ID: "result", Type: "deskmation.set"}}, Connections: model.Connections{"error": {"main": {{{Node: "result", Type: "main"}}}}}}
	if err := store.SaveWorkflow(handler); err != nil {
		t.Fatal(err)
	}
	if _, err := store.PublishWorkflow(handler.ID); err != nil {
		t.Fatal(err)
	}
	wf := &model.Workflow{ID: "main", Name: "Main", Settings: map[string]interface{}{"errorWorkflowId": "handler"}, Nodes: []model.Node{{ID: "start", Type: "deskmation.manualTrigger"}, {ID: "stop", Type: "deskmation.stopAndError", Parameters: map[string]interface{}{"errorMessage": "Sample failure"}}}, Connections: model.Connections{"start": {"main": {{{Node: "stop", Type: "main"}}}}}}
	manager := NewManager(execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store), store, "")
	defer manager.Stop(context.Background())
	failed, err := manager.execution.RunTriggered(context.Background(), wf, "start", nil)
	if err != nil || failed.Status != "error" {
		t.Fatalf("Expected a workflow failure: %+v, %v", failed, err)
	}
	list, err := store.ListExecutions(10)
	if err != nil || len(list) != 2 {
		t.Fatalf("Expected parent and error workflow history: %+v, %v", list, err)
	}
	for _, summary := range list {
		if summary.WorkflowID == "handler" {
			result, err := store.GetExecution(summary.ExecutionID)
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != "success" || result.ParentExecutionID != failed.ExecutionID || len(result.NodeResults["result"].Data[0]) != 1 {
				t.Fatal("The error workflow must receive failure data and keep its parent link")
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _ = manager.execution.RunTriggered(ctx, wf, "start", nil)
	list, _ = store.ListExecutions(10)
	if len(list) != 3 {
		t.Fatal("Cancellation must not start an error workflow")
	}
}

func TestEmailCursorSurvivesManagerRestartAndFailure(t *testing.T) {
	backend := memory.New()
	user, err := backend.Login(&imap.ConnInfo{}, "username", "password")
	if err != nil {
		t.Fatal(err)
	}
	mailbox, err := user.GetMailbox("INBOX")
	if err != nil {
		t.Fatal(err)
	}
	mail := "From: sender@example.org\r\nTo: receiver@example.org\r\nSubject: Sample\r\nContent-Type: text/plain\r\n\r\nHello"
	if err := mailbox.CreateMessage(nil, time.Now(), bytes.NewBufferString(mail)); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	service := server.New(backend)
	service.AllowInsecureAuth = true
	go func() { _ = service.Serve(listener) }()
	defer service.Close()
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	key, err := vault.NewVault(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store.SetVault(key)
	host, portText, _ := net.SplitHostPort(listener.Addr().String())
	var port int
	fmt.Sscan(portText, &port)
	if err := store.SaveCredential(&model.Credential{ID: "mail", Name: "Mail", Type: "imap", Data: map[string]interface{}{"host": host, "port": port, "user": "username", "password": "password", "tlsMode": "none"}}); err != nil {
		t.Fatal(err)
	}
	wf := &model.Workflow{ID: "mail", Nodes: []model.Node{{ID: "email", Type: "deskmation.emailTrigger", Credentials: map[string]string{"imap": "mail"}}, {ID: "result", Type: "deskmation.set"}}, Connections: model.Connections{"email": {"main": {{{Node: "result", Type: "main"}}}}}}
	manager := NewManager(execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store), store, "")
	defer manager.Stop(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := manager.pollEmail(ctx, wf, wf.Nodes[0], nil); err != nil {
		t.Fatal(err)
	}
	cursor, err := store.GetIMAPCursor(wf.ID, "email")
	if err != nil || cursor.UID == 0 {
		t.Fatal("Successful mail processing must save its cursor")
	}
	restarted := NewManager(execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store), store, "")
	defer restarted.Stop(context.Background())
	if _, err := restarted.pollEmail(ctx, wf, wf.Nodes[0], nil); err != nil {
		t.Fatal(err)
	}
	list, _ := store.ListExecutions(10)
	if len(list) != 1 {
		t.Fatal("Restarting must not deliver processed mail again")
	}
	if err := mailbox.CreateMessage(nil, time.Now(), bytes.NewBufferString(mail)); err != nil {
		t.Fatal(err)
	}
	wf.Nodes[1] = model.Node{ID: "result", Type: "deskmation.stopAndError", Parameters: map[string]interface{}{"errorMessage": "Sample failure"}}
	if _, err := restarted.pollEmail(ctx, wf, wf.Nodes[0], nil); err == nil {
		t.Fatal("Mail processing failure must be reported")
	}
	after, _ := store.GetIMAPCursor(wf.ID, "email")
	if after.UID != cursor.UID {
		t.Fatal("Failed mail processing must not advance the cursor")
	}
}
