package core

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes"
)

func TestBinarySpreadsheetCompressionUpload(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		if len(data) < 2 || data[0] != 0x1f || data[1] != 0x8b {
			t.Error("upload must contain gzip bytes")
		}
		_, _ = w.Write([]byte(`{"received":true}`))
	}))
	defer server.Close()
	wf := &model.Workflow{ID: "binary", Nodes: []model.Node{
		{ID: "sheet", Type: "deskmation.spreadsheet", Parameters: map[string]interface{}{"operation": "writeToFile", "sourceMode": "binary", "fileFormat": "csv"}},
		{ID: "archive", Type: "deskmation.compression", Parameters: map[string]interface{}{"operation": "gzip", "sourceMode": "binary"}},
		{ID: "upload", Type: "deskmation.httpRequest", Parameters: map[string]interface{}{"url": server.URL, "method": "POST", "sendBinary": true}},
	}, Connections: model.Connections{"sheet": {"main": {{{Node: "archive", Type: "main"}}}}, "archive": {"main": {{{Node: "upload", Type: "main"}}}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Run(context.Background(), wf, RunOptions{Manual: true})
	if err != nil || result.Status != "success" {
		t.Fatalf("binary pipeline failed: %+v, %v", result, err)
	}
}

func TestBinaryHashUsesExpressionsAndKeepsFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	wf := &model.Workflow{ID: "crypto", Nodes: []model.Node{{ID: "hash", Type: "deskmation.crypto", Parameters: map[string]interface{}{"action": "hmac", "binaryData": true, "secretKey": "{{ $json.secret }}", "keepInput": true, "outputField": "digest"}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Run(context.Background(), wf, RunOptions{NodeID: "hash", Manual: true, InputData: []model.Item{{JSON: map[string]interface{}{"secret": "key", "id": "00123"}, Binary: map[string]model.BinaryData{"data": {FilePath: path}}}}})
	if err != nil || result.Status != "success" {
		t.Fatalf("binary hash failed: %+v, %v", result, err)
	}
	item := result.NodeResults["hash"].Data[0][0]
	if item.JSON["id"] != "00123" || item.JSON["digest"] != "9307b3b915efb5171ff14d8cb55fbcc798c6c0ef1456d66ded1a6aa723a58b7b" {
		t.Fatalf("incorrect binary HMAC: %+v", item)
	}
}

func TestPreviousNodesReuseValidatedOutput(t *testing.T) {
	probe := &recordingNode{inputs: map[string][]model.Item{}}
	node.Register(probe)
	wf := editorWorkflow()
	result, err := NewEngine(node.DefaultRegistry()).Run(context.Background(), wf, RunOptions{NodeID: "join", PreviousOnly: true, SeedOutputs: map[string][][]model.Item{"start": {{{JSON: map[string]interface{}{"value": "cached"}}}}}})
	if err != nil || result.Status != "success" {
		t.Fatalf("preparation failed: %+v, %v", result, err)
	}
	if _, called := probe.inputs["start"]; called {
		t.Fatal("validated upstream output must avoid another execution")
	}
}
