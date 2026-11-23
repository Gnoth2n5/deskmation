package datatable

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestReadAndDeleteIgnoreSavedWriteValues(t *testing.T) {
	for _, operation := range []string{"get", "delete"} {
		called := false
		execution := model.NewExecutionContext(&model.Workflow{})
		execution.DataTable = func(request model.DataTableRequest) ([]model.DataRow, error) {
			called = true
			if request.Values != nil || request.RowID != "row" || request.Filter["key"] != "keep" {
				t.Fatalf("Incorrect request: %+v", request)
			}
			return nil, nil
		}
		current := &model.Node{Parameters: map[string]interface{}{"operation": operation, "tableId": "table", "rowId": "row", "filter": `{"key":"keep"}`, "values": "{{ missingValue() }}"}}
		if _, err := (&DataTableNode{}).Execute(context.Background(), execution, current, nil); err != nil || !called {
			t.Fatalf("%s must ignore write values: %v", operation, err)
		}
	}
}
