package storage

import (
	"deskmation/internal/model"
	"path/filepath"
	"testing"
)

func TestDataTablePersistsTypedUpserts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	s, err := NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	table, err := s.SaveDataTable(model.DataTable{Name: "Example", Columns: []model.DataColumn{{Name: "key", Type: "string"}, {Name: "count", Type: "number"}}})
	if err != nil {
		t.Fatal(err)
	}
	request := model.DataTableRequest{TableID: table.ID, Operation: "upsert", Filter: map[string]interface{}{"key": "item"}, Values: map[string]interface{}{"count": float64(1)}}
	if _, err := s.RunDataTable(request); err != nil {
		t.Fatal(err)
	}
	request.Values["count"] = float64(2)
	if _, err := s.RunDataTable(request); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rows, err := s.RunDataTable(model.DataTableRequest{TableID: table.ID, Operation: "get"})
	if err != nil || len(rows) != 1 || rows[0].Values["count"] != float64(2) {
		t.Fatal("Upsert did not persist")
	}
	request.Values["count"] = "invalid"
	if _, err := s.RunDataTable(request); err == nil {
		t.Fatal("The table accepted an invalid type")
	}
	if _, err := s.RunDataTable(model.DataTableRequest{TableID: table.ID, Operation: "delete"}); err == nil {
		t.Fatal("Delete needs a filter")
	}
}

func TestDataTableReadAndDeleteIgnoreWriteValuesAndMutationLimits(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "table.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	table, err := store.SaveDataTable(model.DataTable{Name: "Test", Columns: []model.DataColumn{{Name: "key", Type: "string"}}})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := store.RunDataTable(model.DataTableRequest{TableID: table.ID, Operation: "insert", Values: map[string]interface{}{"key": "keep"}})
	if err != nil {
		t.Fatal(err)
	}
	id := rows[0].ID
	for _, operation := range []string{"get", "delete"} {
		request := model.DataTableRequest{TableID: table.ID, Operation: operation, RowID: id, Filter: map[string]interface{}{"key": "keep"}, Values: map[string]interface{}{"unused": "invalid"}, Limit: 100}
		if operation == "delete" {
			request.Limit = 20000
		}
		rows, err := store.RunDataTable(request)
		if err != nil || len(rows) != 1 {
			t.Fatalf("%s must ignore unrelated values: %+v, %v", operation, rows, err)
		}
	}
}
