package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

func TestStepRejectsChangedUpstreamInput(t *testing.T) {
	a := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
	wf := &model.Workflow{ID: "test", Nodes: []model.Node{
		{ID: "a", Type: "deskmation.set", Parameters: map[string]interface{}{"mode": "manual", "fields": map[string]interface{}{"value": "original"}}},
		{ID: "b", Type: "deskmation.set", Parameters: map[string]interface{}{}},
	}, Connections: model.Connections{"a": {"main": {{{Node: "b", Type: "main"}}}}}}
	first, err := a.RunWorkflow(wf)
	if err != nil || first.Status != "success" {
		t.Fatalf("initial execution failed: %+v, %v", first, err)
	}
	wf.Nodes[0].Parameters["fields"] = map[string]interface{}{"value": "changed"}
	_, err = a.RunNode(model.NodeExecutionRequest{Workflow: wf, NodeID: "b", SourceExecutionID: first.ExecutionID})
	if err == nil {
		t.Fatal("step must reject input from a different upstream configuration")
	}
}

func TestStartupReportsStorageErrors(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("This test requires an isolated system configuration folder")
	}
	for _, name := range []string{"invalid database", "missing key", "invalid key"} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", folder)
			t.Setenv("APPDATA", folder)
			appDir := filepath.Join(folder, "Deskmation")
			if err := os.Mkdir(appDir, 0700); err != nil {
				t.Fatal(err)
			}
			database := filepath.Join(appDir, "deskmation.db")
			keyPath := filepath.Join(appDir, ".vault.key")
			if name != "invalid key" {
				if err := os.WriteFile(database, []byte("invalid database"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			key := bytes.Repeat([]byte{1}, 32)
			if name == "invalid key" {
				key = key[:31]
			}
			if name != "missing key" {
				if err := os.WriteFile(keyPath, key, 0600); err != nil {
					t.Fatal(err)
				}
			}
			app := NewApp()
			if app.GetStartupError() == "" || app.storage != nil || app.triggers != nil {
				t.Fatal("Startup must report the error without a replacement database")
			}
			if name == "missing key" {
				if _, err := os.Stat(keyPath); !os.IsNotExist(err) {
					t.Fatal("An existing database must not receive a replacement key")
				}
			} else {
				stored, err := os.ReadFile(keyPath)
				if err != nil || !bytes.Equal(stored, key) {
					t.Fatal("The existing key must stay unchanged")
				}
			}
			if _, err := app.RunWorkflow(&model.Workflow{ID: "test"}); err == nil {
				t.Fatal("Execution must stop when startup fails")
			}
		})
	}
}

func TestWritesRequireStorage(t *testing.T) {
	app := &App{}
	for name, action := range map[string]func() error{
		"save workflow":     func() error { return app.SaveWorkflow(&model.Workflow{}) },
		"delete workflow":   func() error { return app.DeleteWorkflow("test") },
		"save credential":   func() error { return app.SaveCredential(&model.Credential{}) },
		"delete credential": func() error { return app.DeleteCredential("test") },
		"clear executions":  app.ClearExecutions,
	} {
		t.Run(name, func(t *testing.T) {
			if err := action(); err == nil {
				t.Fatal("A write without storage must return an error")
			}
		})
	}
	if _, err := app.GetDefaultWorkflow(); err == nil {
		t.Fatal("A default workflow requires storage")
	}
}

func TestStartupKeepsPrimaryStorage(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("This test requires an isolated system configuration folder")
	}
	folder := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", folder)
	t.Setenv("APPDATA", folder)
	app := NewApp()
	if err := app.GetStartupError(); err != "" {
		t.Fatal(err)
	}
	defer app.storage.Close()
	defer app.triggers.Stop(context.Background())
	if err := app.SaveWorkflow(&model.Workflow{ID: "saved", Name: "Saved"}); err != nil {
		t.Fatal(err)
	}
	if err := app.SaveCredential(&model.Credential{ID: "saved", Name: "Saved", Type: "httpBearerAuth", Data: map[string]interface{}{"token": "sample"}}); err != nil {
		t.Fatal(err)
	}
	reloaded := NewApp()
	if err := reloaded.GetStartupError(); err != "" {
		t.Fatal(err)
	}
	defer reloaded.storage.Close()
	defer reloaded.triggers.Stop(context.Background())
	if _, err := reloaded.GetWorkflow("saved"); err != nil {
		t.Fatal(err)
	}
	credential, err := reloaded.GetCredential("saved")
	if err != nil || credential.Data["token"] != "sample" {
		t.Fatalf("The original vault must remain usable: %v", err)
	}
}

func TestCancelExecutionStopsExpression(t *testing.T) {
	app := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
	workflow := &model.Workflow{ID: "test", Nodes: []model.Node{{ID: "set", Type: "deskmation.set", Parameters: map[string]interface{}{
		"fieldsList": []interface{}{map[string]interface{}{"name": "value", "value": "{{ (() => { while (true) {} })() }}"}},
	}}}}
	done := make(chan *model.ExecutionResult, 1)
	go func() { result, _ := app.RunWorkflow(workflow); done <- result }()
	deadline := time.Now().Add(time.Second)
	for {
		app.cancelMu.Lock()
		active := app.activeCancel != nil
		app.cancelMu.Unlock()
		if active {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Execution did not start")
		}
		time.Sleep(time.Millisecond)
	}
	if err := app.CancelExecution(); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-done:
		if result == nil || result.Status != "cancelled" {
			t.Fatalf("Expected a cancelled execution: %+v", result)
		}
	case <-time.After(time.Second):
		t.Fatal("Cancellation did not stop the execution")
	}
}

func TestStepReturnsOnlyNewResults(t *testing.T) {
	a := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
	wf := &model.Workflow{ID: "test", Nodes: []model.Node{{ID: "a", Type: "deskmation.manualTrigger"}, {ID: "b", Type: "deskmation.set"}}, Connections: model.Connections{"a": {"main": {{{Node: "b", Type: "main"}}}}}}
	first, err := a.RunWorkflow(wf)
	if err != nil {
		t.Fatal(err)
	}
	result, err := a.RunNode(model.NodeExecutionRequest{Workflow: wf, NodeID: "b", SourceExecutionID: first.ExecutionID})
	if err != nil || len(result.NodeResults) != 1 {
		t.Fatalf("step must return only refreshed data: %+v, %v", result, err)
	}
	if len(a.lastExecution.NodeResults) != 2 {
		t.Fatal("server must keep upstream data for later steps")
	}
}

func TestExecutionKeepsPartialResultsOnCancellation(t *testing.T) {
	a := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, _ := a.engine.Run(ctx, &model.Workflow{ID: "test", Nodes: []model.Node{{ID: "a", Type: "deskmation.manualTrigger"}}}, core.RunOptions{Manual: true})
	if result.Status != "cancelled" {
		t.Fatalf("incorrect status: %+v", result)
	}
}
