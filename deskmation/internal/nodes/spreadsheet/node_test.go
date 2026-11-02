package spreadsheet

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"deskmation/internal/model"
)

func TestSpreadsheet_CSV_WriteAndRead(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "csv_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	csvPath := filepath.Join(tempDir, "customers.csv")
	n := &SpreadsheetNode{}

	// 1. Write CSV
	writeDef := &model.Node{
		ID:   "csv_write",
		Type: "deskmation.spreadsheet",
		Parameters: map[string]interface{}{
			"operation": "writeToFile",
			"filePath":  csvPath,
		},
	}
	items := []model.Item{
		{JSON: map[string]interface{}{"id": int64(1), "name": "Alice", "score": 95.5}},
		{JSON: map[string]interface{}{"id": int64(2), "name": "Bob", "score": 88.0}},
	}
	resWrite, err := n.Execute(context.Background(), nil, writeDef, items)
	if err != nil {
		t.Fatalf("CSV Write failed: %v", err)
	}
	if resWrite[0][0].JSON["rowsWritten"] != 2 {
		t.Errorf("Expected 2 rows written, got %v", resWrite[0][0].JSON["rowsWritten"])
	}

	// 2. Read CSV
	readDef := &model.Node{
		ID:   "csv_read",
		Type: "deskmation.spreadsheet",
		Parameters: map[string]interface{}{
			"operation": "readFromFile",
			"filePath":  csvPath,
		},
	}
	resRead, err := n.Execute(context.Background(), nil, readDef, nil)
	if err != nil {
		t.Fatalf("CSV Read failed: %v", err)
	}

	if len(resRead) != 1 || len(resRead[0]) != 2 {
		t.Fatalf("Expected 2 read items, got %d", len(resRead[0]))
	}

	if resRead[0][0].JSON["name"] != "Alice" || resRead[0][1].JSON["name"] != "Bob" {
		t.Errorf("Unexpected read data: %+v", resRead[0])
	}
}

func TestSpreadsheet_Excel_WriteAndRead(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "xlsx_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	xlsxPath := filepath.Join(tempDir, "report.xlsx")
	n := &SpreadsheetNode{}

	// 1. Write Excel
	writeDef := &model.Node{
		ID:   "xlsx_write",
		Type: "deskmation.spreadsheet",
		Parameters: map[string]interface{}{
			"operation": "writeToFile",
			"filePath":  xlsxPath,
			"sheetName": "Sales",
		},
	}
	items := []model.Item{
		{JSON: map[string]interface{}{"product": "Laptop", "price": int64(1200), "inStock": true}},
		{JSON: map[string]interface{}{"product": "Mouse", "price": int64(25), "inStock": true}},
	}
	resWrite, err := n.Execute(context.Background(), nil, writeDef, items)
	if err != nil {
		t.Fatalf("Excel Write failed: %v", err)
	}
	if resWrite[0][0].JSON["rowsWritten"] != 2 {
		t.Errorf("Expected 2 rows written, got %v", resWrite[0][0].JSON["rowsWritten"])
	}

	// 2. Read Excel
	readDef := &model.Node{
		ID:   "xlsx_read",
		Type: "deskmation.spreadsheet",
		Parameters: map[string]interface{}{
			"operation": "readFromFile",
			"filePath":  xlsxPath,
			"sheetName": "Sales",
		},
	}
	resRead, err := n.Execute(context.Background(), nil, readDef, nil)
	if err != nil {
		t.Fatalf("Excel Read failed: %v", err)
	}

	if len(resRead) != 1 || len(resRead[0]) != 2 {
		t.Fatalf("Expected 2 read items, got %d", len(resRead[0]))
	}

	if resRead[0][0].JSON["product"] != "Laptop" || resRead[0][1].JSON["product"] != "Mouse" {
		t.Errorf("Unexpected read data: %+v", resRead[0])
	}
}

