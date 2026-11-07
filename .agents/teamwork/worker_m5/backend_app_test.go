package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"deskmation/internal/model"
)

func openTestApp(t *testing.T) *App {
	t.Helper()
	app := NewApp()
	if app.storage == nil || app.vault == nil {
		t.Fatal("App storage or vault is unavailable")
	}
	t.Cleanup(func() { _ = app.storage.Close() })
	return app
}

func TestAppSavedBranchesRunAfterReopen(t *testing.T) {
	for _, nodeType := range []string{"deskmation.if", "deskmation.switch"} {
		outputs := 2
		if nodeType == "deskmation.switch" {
			outputs = 5
		}
		for chosen := 0; chosen < outputs; chosen++ {
			t.Run(fmt.Sprintf("%s/output-%d", nodeType, chosen), func(t *testing.T) {
				owned := t.TempDir()
				t.Setenv("XDG_CONFIG_HOME", owned)
				t.Setenv("APPDATA", owned)
				app := openTestApp(t)
				params := map[string]interface{}{"field": "triggered", "operation": "equals", "value": "true"}
				if nodeType == "deskmation.if" && chosen == 1 {
					params["value"] = "false"
				}
				if nodeType == "deskmation.switch" {
					params["rules"] = []interface{}{}
					if chosen < 4 {
						params["rules"] = []interface{}{map[string]interface{}{
							"output": float64(chosen), "field": "triggered", "operation": "equals", "value": "true",
						}}
					}
				}
				wf := &model.Workflow{
					ID: "local-final", Name: "Local final check", Active: false,
					Nodes: []model.Node{
						{ID: "start", Name: "Manual", Type: "deskmation.manualTrigger", Parameters: map[string]interface{}{}},
						{ID: "branch", Name: "Branch", Type: nodeType, Parameters: params},
					},
					Connections: model.Connections{
						"start":  {"main": {{{Node: "branch", Type: "main", Index: 0}}}},
						"branch": {"main": make([][]model.ConnectionTarget, outputs)},
					},
					Settings: map[string]interface{}{"localCheck": true},
				}
				for port := 0; port < outputs; port++ {
					id := fmt.Sprintf("target-%d", port)
					wf.Nodes = append(wf.Nodes, model.Node{
						ID: id, Name: id, Type: "deskmation.set",
						Position:   model.Position{X: float64(port * 100), Y: float64(port * 50)},
						Parameters: map[string]interface{}{"fields": fmt.Sprintf(`{"port":%d}`, port)},
					})
					wf.Connections["branch"]["main"][port] = []model.ConnectionTarget{{Node: id, Type: "main", Index: 0}}
				}
				if err := app.SaveWorkflow(wf); err != nil {
					t.Fatal(err)
				}
				if err := app.storage.Close(); err != nil {
					t.Fatal(err)
				}
				app = openTestApp(t)
				loaded, err := app.GetWorkflow(wf.ID)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(loaded.Nodes, wf.Nodes) || !reflect.DeepEqual(loaded.Connections, wf.Connections) || !reflect.DeepEqual(loaded.Settings, wf.Settings) {
					t.Fatal("Saved nodes, output indices, positions, or settings changed")
				}
				result, err := app.RunWorkflow(loaded)
				if err != nil || result == nil || result.Status != "success" {
					t.Fatalf("Local execution failed: result=%+v, err=%v", result, err)
				}
				if len(result.NodeResults) != 3 || len(result.NodeResults["branch"].Data) != outputs {
					t.Fatalf("Unexpected branch execution: %+v", result.NodeResults)
				}
				chosenID := fmt.Sprintf("target-%d", chosen)
				terminal, ok := result.NodeResults[chosenID]
				if !ok || len(terminal.Data) != 1 || len(terminal.Data[0]) != 1 || terminal.Data[0][0].JSON["port"] != float64(chosen) {
					t.Fatalf("Output %d did not reach its saved target: %+v", chosen, terminal)
				}
				stored, err := app.GetExecution(result.ExecutionID)
				if err != nil || stored.Status != "success" || len(stored.NodeResults) != 3 {
					t.Fatalf("Execution history did not persist: %+v, %v", stored, err)
				}
				list, err := app.ListExecutions(1)
				if err != nil || len(list) != 1 || list[0].WorkflowName != wf.Name {
					t.Fatalf("Execution summary is incorrect: %+v, %v", list, err)
				}
				if err := app.ClearExecutions(); err != nil {
					t.Fatal(err)
				}
				list, err = app.ListExecutions(1)
				if err != nil || len(list) != 0 {
					t.Fatal("Execution history did not clear")
				}
				if err := app.DeleteWorkflow(wf.ID); err != nil {
					t.Fatal(err)
				}
				if _, err := app.GetWorkflow(wf.ID); err == nil {
					t.Fatal("Deleted workflow is still present")
				}
			})
		}
	}
}

func TestAppCredentialPersistsWithPrivateVault(t *testing.T) {
	owned := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", owned)
	t.Setenv("APPDATA", owned)
	app := openTestApp(t)
	credential := &model.Credential{ID: "local-final-credential", Name: "Local check", Type: "httpBearerAuth", Data: map[string]interface{}{"token": "local-final-fake-value"}}
	if err := app.SaveCredential(credential); err != nil {
		t.Fatal(err)
	}
	if credential.DataEncrypted == "" || bytes.Contains([]byte(credential.DataEncrypted), []byte("local-final-fake-value")) {
		t.Fatal("Credential has no encrypted payload")
	}
	if err := app.storage.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(owned, "Deskmation", "deskmation.db"))
	if err != nil || bytes.Contains(raw, []byte("local-final-fake-value")) {
		t.Fatal("Database contains the fake credential value or cannot be read")
	}
	app = openTestApp(t)
	loaded, err := app.GetCredential(credential.ID)
	if err != nil || loaded.Data["token"] != "local-final-fake-value" {
		t.Fatalf("Credential did not decrypt after reopen: %+v, %v", loaded, err)
	}
	summaries, err := app.ListCredentials()
	if err != nil || len(summaries) != 1 {
		t.Fatal("Credential summary is missing")
	}
	encoded, err := json.Marshal(summaries)
	if err != nil || bytes.Contains(encoded, []byte("local-final-fake-value")) || bytes.Contains(encoded, []byte("dataEncrypted")) {
		t.Fatal("Credential summary contains credential data")
	}
	if err := app.DeleteCredential(credential.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := app.GetCredential(credential.ID); err == nil {
		t.Fatal("Deleted credential is still present")
	}
}
