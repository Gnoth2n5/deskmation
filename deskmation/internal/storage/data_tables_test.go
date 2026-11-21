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
