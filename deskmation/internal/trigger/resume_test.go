package trigger

import (
	"context"
	"deskmation/internal/core"
	"deskmation/internal/execution"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestResumeFormValidatesFieldsAndKeepsSourceLinks(t *testing.T) {
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "form.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	service := execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store)
	defer service.Stop(context.Background())
	server := newWebhookServer(service, store, "127.0.0.1:0", nil)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Stop(context.Background())
	wf := &model.Workflow{ID: "form", Nodes: []model.Node{
		{ID: "source", Name: "Source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [{json:{userId:7}}];`}},
		{ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"mode": "form", "formTitle": "<b>Review</b>", "formFields": []interface{}{map[string]interface{}{"name": "score", "label": "Score", "type": "number", "required": true}, map[string]interface{}{"name": "consent", "label": "Confirm", "type": "checkbox", "required": true}}}},
		{ID: "done", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{score:$json.score,userId:$('Source').item.json.userId}};`}},
	}, Connections: model.Connections{"source": {"main": {{{Node: "wait"}}}}, "wait": {"main": {{{Node: "done"}}}}}}
	result, err := service.RunWorkflow(wf)
	if err != nil || result.Status != "waiting" {
		t.Fatalf("Pause: %v", err)
	}
	link := result.Checkpoint.Wait.ResumeURL
	response, err := http.Get(link)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || !strings.Contains(string(body), "&lt;b&gt;Review&lt;/b&gt;") {
		t.Fatal("The form title was not escaped")
	}
	response, err = http.PostForm(link, url.Values{"score": {"wrong"}, "consent": {"on"}})
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatal("The form accepted an invalid number")
	}
	pending, _ := store.GetExecution(result.ExecutionID)
	if pending.Status != "waiting" {
		t.Fatal("Invalid form data consumed the waiting execution")
	}
	response, err = http.PostForm(link, url.Values{"score": {"9.5"}, "consent": {"on"}})
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("Resume returned %d", response.StatusCode)
	}
	finished, err := store.GetExecution(result.ExecutionID)
	if err != nil || finished.Status != "success" {
		t.Fatalf("Form execution: %v", err)
	}
	item := finished.NodeResults["done"].Data[0][0]
	if item.JSON["score"] != 9.5 || item.JSON["userId"] != float64(7) {
		t.Fatalf("Unexpected form output: %+v", item.JSON)
	}
	response, err = http.PostForm(link, url.Values{"score": {"9.5"}, "consent": {"on"}})
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 404 {
		t.Fatal("A used form link was accepted")
	}
}

func TestResumeWebhookKeepsOriginalExecution(t *testing.T) {
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "webhook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	service := execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store)
	defer service.Stop(context.Background())
	server := newWebhookServer(service, store, "127.0.0.1:0", nil)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Stop(context.Background())
	wf := &model.Workflow{ID: "webhook", Nodes: []model.Node{{ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"mode": "webhook"}}, {ID: "done", Type: "deskmation.set"}}, Connections: model.Connections{"wait": {"main": {{{Node: "done"}}}}}}
	result, err := service.RunWorkflow(wf)
	if err != nil || result.Status != "waiting" {
		t.Fatalf("Pause: %v", err)
	}
	response, err := http.Post(result.Checkpoint.Wait.ResumeURL, "application/json", strings.NewReader(`{"approved":true}`))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("Resume returned %d", response.StatusCode)
	}
	finished, err := store.GetExecution(result.ExecutionID)
	if err != nil || finished.Status != "success" || finished.NodeResults["done"].Data[0][0].JSON["body"].(map[string]interface{})["approved"] != true {
		t.Fatal("The webhook data or execution ID was lost")
	}
}

func TestPausedReceiptAdvancesAfterResume(t *testing.T) {
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "receipt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	service := execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store)
	manager := NewManager(service, store, "")
	defer manager.Stop(context.Background())
	defer service.Stop(context.Background())
	cursor := model.IMAPCursor{Identity: "mailbox", UIDValidity: 1, UID: 1}
	if err := store.SaveIMAPCursor("mail", "input", model.IMAPCursor{Identity: cursor.Identity, UIDValidity: cursor.UIDValidity}); err != nil {
		t.Fatal(err)
	}
	wf := &model.Workflow{ID: "mail", Nodes: []model.Node{{ID: "input", Type: "deskmation.workflowInputTrigger"}, {ID: "wait", Type: "deskmation.wait", Parameters: map[string]interface{}{"mode": "webhook"}}}, Connections: model.Connections{"input": {"main": {{{Node: "wait"}}}}}}
	result, err := service.RunTriggered(context.Background(), wf, "input", []model.Item{{JSON: map[string]interface{}{"mail": true}}}, cursor)
	if err != nil || result.Status != "waiting" {
		t.Fatalf("Pause: %v", err)
	}
	pending, err := store.HasPendingIMAPExecution(wf.ID, "input", cursor)
	if err != nil || !pending {
		t.Fatal("A paused receipt was not kept pending")
	}
	before, _ := store.GetIMAPCursor(wf.ID, "input")
	if before.UID != 0 {
		t.Fatal("A paused receipt advanced before completion")
	}
	if _, err := service.ResumeWithToken(context.Background(), result.Checkpoint.Wait.Token, []model.Item{{JSON: map[string]interface{}{"approved": true}}}); err != nil {
		t.Fatal(err)
	}
	after, _ := store.GetIMAPCursor(wf.ID, "input")
	if after.UID != 1 {
		t.Fatal("The completed receipt did not advance")
	}
}
