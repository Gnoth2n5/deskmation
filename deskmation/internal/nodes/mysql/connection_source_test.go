package mysql

import (
	"deskmation/internal/model"
	"strings"
	"testing"
)

func TestConnectionSourcePreservesLegacyPrecedence(t *testing.T) {
	execution := model.NewExecutionContext(&model.Workflow{})
	execution.SetCredential("saved", map[string]interface{}{"host": "credential.example"})
	current := &model.Node{Credentials: map[string]string{"mysqlAuth": "saved"}, Parameters: map[string]interface{}{"connectionString": "root@tcp(url.example:3306)/database", "host": "fields.example"}}
	for _, test := range []struct{ mode, contains string }{{"", "url.example"}, {"url", "url.example"}, {"credential", "credential.example"}, {"fields", "fields.example"}} {
		current.Parameters["connectionMode"] = test.mode
		value, err := BuildDSN(execution, current, model.Item{}, nil)
		if err != nil || !strings.Contains(value, test.contains) {
			t.Fatalf("%s selected the wrong source: %v", test.mode, err)
		}
	}
	if current.Parameters["connectionString"] != "root@tcp(url.example:3306)/database" || current.Credentials["mysqlAuth"] != "saved" {
		t.Fatal("Connection selection must keep inactive settings")
	}
	current.Parameters["connectionMode"] = "url"
	current.Parameters["connectionString"] = ""
	if _, err := BuildDSN(execution, current, model.Item{}, nil); err == nil {
		t.Fatal("An empty selected root@tcp(url.example:3306)/database must not use another source")
	}
}
