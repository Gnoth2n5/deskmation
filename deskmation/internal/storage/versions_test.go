package storage

import (
	"database/sql"
	"deskmation/internal/model"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func TestDraftDoesNotReplacePublishedVersion(t *testing.T) {
	s, err := NewStorage(filepath.Join(t.TempDir(), "versions.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	wf := &model.Workflow{ID: "wf", Name: "First", Active: true, Nodes: []model.Node{{ID: "start", Type: "deskmation.manualTrigger"}}}
	if err := s.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	first := wf.VersionID
	wf.Name = "Draft"
	if err := s.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	published, err := s.GetPublishedWorkflow(wf.ID)
	if err != nil || published.Name != "First" || published.VersionID != first {
		t.Fatalf("Published graph changed: %+v %v", published, err)
	}
	draft, err := s.GetWorkflow(wf.ID)
	if err != nil || draft.Name != "Draft" || draft.VersionID == first {
		t.Fatalf("Draft is missing: %+v %v", draft, err)
	}
	versions, err := s.ListWorkflowVersions(wf.ID)
	if err != nil || len(versions) != 2 {
		t.Fatalf("Versions: %+v %v", versions, err)
	}
	if err := s.SaveWorkflow(wf); err != nil {
		t.Fatal(err)
	}
	versions, _ = s.ListWorkflowVersions(wf.ID)
	if len(versions) != 2 {
		t.Fatal("An unchanged save created a version")
	}
	if _, err := s.PublishWorkflow(wf.ID); err != nil {
		t.Fatal(err)
	}
	published, _ = s.GetPublishedWorkflow(wf.ID)
	if published.Name != "Draft" {
		t.Fatal("Publish did not select the draft")
	}
	if _, err := s.RestoreWorkflowVersion(wf.ID, first); err != nil {
		t.Fatal(err)
	}
	published, _ = s.GetPublishedWorkflow(wf.ID)
	draft, _ = s.GetWorkflow(wf.ID)
	if published.Name != "Draft" || draft.Name != "First" {
		t.Fatal("Restore changed the published version")
	}
	if _, err := s.GetWorkflowVersion("other", first); err == nil {
		t.Fatal("A version belongs to another workflow")
	}
}

func TestMigrationPreservesExistingActiveGraph(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE workflows(id TEXT PRIMARY KEY,name TEXT NOT NULL,active INTEGER NOT NULL,data_json TEXT NOT NULL,created_at DATETIME NOT NULL,updated_at DATETIME NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	wf := model.Workflow{ID: "old", Name: "Existing", Active: true}
	data, _ := json.Marshal(wf)
	now := time.Now()
	if _, err := db.Exec("INSERT INTO workflows VALUES(?,?,?,?,?,?)", wf.ID, wf.Name, 1, string(data), now, now); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	published, err := s.GetPublishedWorkflow(wf.ID)
	if err != nil || published.Name != wf.Name || !published.Active {
		t.Fatalf("Migration: %+v %v", published, err)
	}
	s.Close()
	s, err = NewStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	versions, err := s.ListWorkflowVersions(wf.ID)
	if err != nil || len(versions) != 1 {
		t.Fatalf("Repeated migration: %+v %v", versions, err)
	}
}

func TestDraftSaveKeepsActivationAndChecksPublishVersion(t *testing.T) {
	s, err := NewStorage(filepath.Join(t.TempDir(), "draft.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	wf := &model.Workflow{ID: "draft", Name: "First", Active: true}
	if err := s.SaveDraft(wf); err != nil {
		t.Fatal(err)
	}
	if wf.Active || wf.PublishedVersionID != "" {
		t.Fatal("Saving a draft activated it")
	}
	first := wf.VersionID
	if _, err := s.PublishWorkflow(wf.ID, first); err != nil {
		t.Fatal(err)
	}
	wf.Name = "Edited"
	wf.Active = false
	if err := s.SaveDraft(wf); err != nil {
		t.Fatal(err)
	}
	if !wf.Active || wf.PublishedVersionID != first {
		t.Fatal("Draft edits changed activation or publication")
	}
	if _, err := s.PublishWorkflow(wf.ID, first); err == nil {
		t.Fatal("Publish accepted an older draft revision")
	}
}
