package setfields

import (
	"context"
	"testing"

	"deskmation/internal/model"
	"deskmation/internal/node"
)

func TestSelectedEditorKeepsSavedValuesAndPrecedence(t *testing.T) {
	for _, test := range []struct {
		editor string
		value  interface{}
	}{{"", float64(3)}, {"manual", float64(2)}, {"json", float64(3)}} {
		current := &model.Node{Parameters: map[string]interface{}{
			"fieldEditor": test.editor, "fieldsList": []interface{}{map[string]interface{}{"name": "value", "value": "1"}},
			"assignments": []interface{}{map[string]interface{}{"name": "value", "type": "number", "numberValue": float64(2)}},
			"fields":      `{"value":3}`,
		}}
		output, err := (&SetFieldsNode{}).Execute(context.Background(), nil, current, nil)
		if err != nil || output[0][0].JSON["value"] != test.value {
			t.Fatalf("Incorrect editor %s: %+v, %v", test.editor, output, err)
		}
		if current.Parameters["fields"] != `{"value":3}` {
			t.Fatal("Execution must keep inactive saved fields")
		}
	}
}

func TestJSONEditorIgnoresInactiveAssignmentValidation(t *testing.T) {
	parameters, err := node.PrepareParameters(Properties, map[string]interface{}{"fieldEditor": "json", "fields": `{"value":3}`, "assignments": []interface{}{map[string]interface{}{"name": ""}}}, false)
	if err != nil {
		t.Fatal(err)
	}
	output, err := (&SetFieldsNode{}).Execute(context.Background(), nil, &model.Node{Parameters: parameters}, nil)
	if err != nil || output[0][0].JSON["value"] != float64(3) {
		t.Fatalf("JSON editor must ignore inactive rows: %+v, %v", output, err)
	}
}
