package spreadsheet

import (
	"context"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestExcelWriteIgnoresReadAndCSVOptions(t *testing.T) {
	current := &model.Node{Parameters: map[string]interface{}{
		"operation": "writeToFile", "fileFormat": "xlsx", "filePath": filepath.Join(t.TempDir(), "report.xlsx"),
		"delimiter": "invalid", "headerRow": "{{ missingValue() }}", "range": "invalid", "readAsString": true,
	}}
	output, err := (&SpreadsheetNode{}).Execute(context.Background(), nil, current, []model.Item{{JSON: map[string]interface{}{"value": 1}}})
	if err != nil || output[0][0].JSON["rowsWritten"] != 1 {
		t.Fatalf("Excel write must ignore unrelated options: %v", err)
	}
}
