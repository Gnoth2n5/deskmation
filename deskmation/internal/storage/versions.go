package storage

import (
	"database/sql"
	"deskmation/internal/model"
	"encoding/json"
	"fmt"
	"time"
)

func (s *Storage) initVersions() error {
	_, err := s.db.Exec(`
	CREATE TABLE IF NOT EXISTS workflow_versions (id TEXT PRIMARY KEY, workflow_id TEXT NOT NULL, data_json TEXT NOT NULL, created_at DATETIME NOT NULL);
	CREATE INDEX IF NOT EXISTS workflow_versions_workflow_idx ON workflow_versions (workflow_id, created_at DESC);
	CREATE TABLE IF NOT EXISTS workflow_publications (workflow_id TEXT PRIMARY KEY, version_id TEXT NOT NULL);
	INSERT OR IGNORE INTO workflow_versions SELECT 'legacy_' || id, id, data_json, updated_at FROM workflows WHERE NOT EXISTS (SELECT 1 FROM workflow_versions v WHERE v.workflow_id=workflows.id);
	INSERT OR IGNORE INTO workflow_publications SELECT id, 'legacy_' || id FROM workflows WHERE active=1 AND EXISTS (SELECT 1 FROM workflow_versions v WHERE v.id='legacy_' || workflows.id);
	`)
	return err
}

type workflowScanner interface{ Scan(...interface{}) error }

func readWorkflow(row workflowScanner) (*model.Workflow, error) {
	var data string
	var active bool
	var version, published string
	if err := row.Scan(&data, &active, &version, &published); err != nil {
		return nil, err
	}
	var wf model.Workflow
	if err := json.Unmarshal([]byte(data), &wf); err != nil {
		return nil, fmt.Errorf("Workflow data could not be read: %w", err)
	}
	wf.Active, wf.VersionID, wf.PublishedVersionID = active, version, published
	return &wf, nil
}

const draftQuery = `SELECT w.data_json,w.active,COALESCE((SELECT id FROM workflow_versions v WHERE v.workflow_id=w.id ORDER BY created_at DESC,id DESC LIMIT 1),''),COALESCE(p.version_id,'') FROM workflows w LEFT JOIN workflow_publications p ON p.workflow_id=w.id`

func (s *Storage) GetWorkflow(id string) (*model.Workflow, error) {
	wf, err := readWorkflow(s.db.QueryRow(draftQuery+" WHERE w.id=?", id))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Workflow %q does not exist", id)
	}
	return wf, err
}

func (s *Storage) ListWorkflows() ([]*model.Workflow, error) {
	rows, err := s.db.Query(draftQuery + " ORDER BY w.updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []*model.Workflow{}
	for rows.Next() {
		wf, err := readWorkflow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, wf)
	}
	return list, rows.Err()
}

func versionContent(wf model.Workflow) ([]byte, error) {
	wf.Active = false
	wf.VersionID = ""
	wf.PublishedVersionID = ""
	wf.CreatedAt = time.Time{}
	wf.UpdatedAt = time.Time{}
	return json.Marshal(wf)
}

func (s *Storage) SaveWorkflow(wf *model.Workflow) error {
	return s.saveWorkflow(wf, false)
}

func (s *Storage) SaveDraft(wf *model.Workflow) error { return s.saveWorkflow(wf, true) }

func (s *Storage) saveWorkflow(wf *model.Workflow, draft bool) error {
	if wf == nil || wf.ID == "" {
		return fmt.Errorf("Workflow ID is required")
	}
	snapshot := *wf
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	previous, err := readWorkflow(tx.QueryRow(draftQuery+" WHERE w.id=?", wf.ID))
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	changed := true
	if previous == nil {
		snapshot.VersionID = ""
		snapshot.PublishedVersionID = ""
	}
	if draft {
		snapshot.Active = previous != nil && previous.Active
	}
	if previous != nil {
		before, err := versionContent(*previous)
		if err != nil {
			return err
		}
		after, err := versionContent(snapshot)
		if err != nil {
			return err
		}
		changed = string(before) != string(after)
		snapshot.VersionID = previous.VersionID
		snapshot.PublishedVersionID = previous.PublishedVersionID
		snapshot.CreatedAt = previous.CreatedAt
	}
	now := time.Now().UTC()
	if snapshot.CreatedAt.IsZero() {
		snapshot.CreatedAt = now
	}
	snapshot.UpdatedAt = now
	if previous == nil || changed {
		snapshot.VersionID = fmt.Sprintf("ver_%d", now.UnixNano())
	}
	// Existing activation callers publish only when they enable the workflow.
	publish := !draft && snapshot.Active && (previous == nil || !previous.Active)
	if publish {
		snapshot.PublishedVersionID = snapshot.VersionID
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("Workflow data could not be saved: %w", err)
	}
	if previous == nil || changed {
		if _, err := tx.Exec("INSERT INTO workflow_versions (id,workflow_id,data_json,created_at) VALUES (?,?,?,?)", snapshot.VersionID, snapshot.ID, string(data), now); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`INSERT INTO workflows (id,name,active,data_json,created_at,updated_at) VALUES (?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,active=excluded.active,data_json=excluded.data_json,updated_at=excluded.updated_at`, snapshot.ID, snapshot.Name, snapshot.Active, string(data), snapshot.CreatedAt, now)
	if err != nil {
		return err
	}
	if publish {
		if _, err := tx.Exec("INSERT INTO workflow_publications (workflow_id,version_id) VALUES (?,?) ON CONFLICT(workflow_id) DO UPDATE SET version_id=excluded.version_id", snapshot.ID, snapshot.VersionID); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	*wf = snapshot
	return nil
}

func (s *Storage) PublishWorkflow(id string, expected ...string) (*model.Workflow, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	wf, err := readWorkflow(tx.QueryRow(draftQuery+" WHERE w.id=?", id))
	if err != nil {
		return nil, err
	}
	if wf.VersionID == "" {
		return nil, fmt.Errorf("Save the workflow before publishing")
	}
	if len(expected) > 0 && expected[0] != wf.VersionID {
		return nil, fmt.Errorf("The draft changed. Save and publish it again")
	}
	if _, err := tx.Exec("INSERT INTO workflow_publications (workflow_id,version_id) VALUES (?,?) ON CONFLICT(workflow_id) DO UPDATE SET version_id=excluded.version_id", id, wf.VersionID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec("UPDATE workflows SET active=1 WHERE id=?", id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	wf.Active = true
	wf.PublishedVersionID = wf.VersionID
	return wf, nil
}

func (s *Storage) SetWorkflowActive(id string, active bool) (*model.Workflow, error) {
	if active {
		return s.PublishWorkflow(id)
	}
	if _, err := s.db.Exec("UPDATE workflows SET active=0 WHERE id=?", id); err != nil {
		return nil, err
	}
	return s.GetWorkflow(id)
}

func (s *Storage) GetPublishedWorkflow(id string) (*model.Workflow, error) {
	wf, err := readWorkflow(s.db.QueryRow(`SELECT v.data_json,w.active,v.id,p.version_id FROM workflow_publications p JOIN workflow_versions v ON v.id=p.version_id JOIN workflows w ON w.id=p.workflow_id WHERE w.id=?`, id))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Publish workflow %q before running it automatically", id)
	}
	return wf, err
}

func (s *Storage) ListPublishedWorkflows() ([]*model.Workflow, error) {
	rows, err := s.db.Query(`SELECT v.data_json,w.active,v.id,p.version_id FROM workflow_publications p JOIN workflow_versions v ON v.id=p.version_id JOIN workflows w ON w.id=p.workflow_id WHERE w.active=1 ORDER BY w.updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []*model.Workflow{}
	for rows.Next() {
		wf, err := readWorkflow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, wf)
	}
	return list, rows.Err()
}

func (s *Storage) ListWorkflowVersions(id string) ([]model.WorkflowVersion, error) {
	rows, err := s.db.Query(`SELECT v.id,v.data_json,v.created_at,COALESCE(p.version_id=v.id,0) FROM workflow_versions v LEFT JOIN workflow_publications p ON p.workflow_id=v.workflow_id WHERE v.workflow_id=? ORDER BY v.created_at DESC,v.id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []model.WorkflowVersion{}
	for rows.Next() {
		var item model.WorkflowVersion
		var data string
		if err := rows.Scan(&item.VersionID, &data, &item.CreatedAt, &item.Published); err != nil {
			return nil, err
		}
		var wf model.Workflow
		if err := json.Unmarshal([]byte(data), &wf); err != nil {
			return nil, err
		}
		item.WorkflowID = id
		item.Name = wf.Name
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *Storage) GetWorkflowVersion(id, version string) (*model.Workflow, error) {
	var data string
	if err := s.db.QueryRow("SELECT data_json FROM workflow_versions WHERE id=? AND workflow_id=?", version, id).Scan(&data); err != nil {
		return nil, err
	}
	var wf model.Workflow
	if err := json.Unmarshal([]byte(data), &wf); err != nil {
		return nil, err
	}
	wf.VersionID = version
	return &wf, nil
}

func (s *Storage) RestoreWorkflowVersion(id, version string) (*model.Workflow, error) {
	wf, err := s.GetWorkflowVersion(id, version)
	if err != nil {
		return nil, err
	}
	current, err := s.GetWorkflow(id)
	if err != nil {
		return nil, err
	}
	wf.Active = current.Active
	if err := s.SaveWorkflow(wf); err != nil {
		return nil, err
	}
	return wf, nil
}
