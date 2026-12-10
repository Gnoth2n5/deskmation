package postgres

import (
	"deskmation/internal/model"
	"strings"
	"testing"
)

func TestConnectionSourcePreservesLegacyPrecedence(t *testing.T) {
	execution := model.NewExecutionContext(&model.Workflow{})
	execution.SetCredential("saved", map[string]interface{}{"host": "credential.example"})
	current := &model.Node{Credentials: map[string]string{"postgresAuth": "saved"}, Parameters: map[string]interface{}{"connectionString": "postgres://url.example/database", "host": "fields.example"}}
	for _, test := range []struct{ mode, contains string }{{"", "url.example"}, {"url", "url.example"}, {"credential", "credential.example"}, {"fields", "fields.example"}} {
		current.Parameters["connectionMode"] = test.mode
		value, err := BuildConnectionString(execution, current, model.Item{}, nil)
		if err != nil || !strings.Contains(value, test.contains) {
			t.Fatalf("%s selected the wrong source: %v", test.mode, err)
		}
	}
	if current.Parameters["connectionString"] != "postgres://url.example/database" || current.Credentials["postgresAuth"] != "saved" {
		t.Fatal("Connection selection must keep inactive settings")
	}
	current.Parameters["connectionMode"] = "url"
	current.Parameters["connectionString"] = ""
	if _, err := BuildConnectionString(execution, current, model.Item{}, nil); err == nil {
		t.Fatal("An empty selected postgres://url.example/database must not use another source")
	}
}
