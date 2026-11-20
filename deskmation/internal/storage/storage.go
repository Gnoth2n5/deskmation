package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/vault"
	_ "modernc.org/sqlite"
)

// Storage quản lý lưu trữ SQLite cục bộ
type Storage struct {
	db    *sql.DB
	vault *vault.Vault
}

// NewStorage khởi tạo database SQLite tại đường dẫn chỉ định
// (thường là %APPDATA%/Deskmation hoặc ~/.config/deskmation)
func NewStorage(dbPath string) (*Storage, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("Storage operation failed: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("Storage operation failed: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Storage{db: db}
	if err := s.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("Storage operation failed: %w", err)
	}

	return s, nil
}

// initSchema tạo các bảng cần thiết nếu chưa tồn tại
func (s *Storage) initSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS workflows (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		active INTEGER NOT NULL DEFAULT 0,
		data_json TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS executions (
		id TEXT PRIMARY KEY,
		workflow_id TEXT NOT NULL,
		status TEXT NOT NULL,
		data_json TEXT NOT NULL,
		started_at DATETIME NOT NULL,
		finished_at DATETIME NOT NULL
	);
	CREATE INDEX IF NOT EXISTS executions_started_at_idx ON executions (started_at);
	CREATE TABLE IF NOT EXISTS imap_cursors (
		workflow_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		identity TEXT NOT NULL,
		uid_validity INTEGER NOT NULL,
		uid INTEGER NOT NULL,
		PRIMARY KEY (workflow_id, node_id)
	);

	CREATE TABLE IF NOT EXISTS credentials (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		data_encrypted TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);
	`
	_, err := s.db.Exec(query)
	return err
}

// SetVault liên kết Vault mã hóa với Storage
func (s *Storage) SetVault(v *vault.Vault) {
	s.vault = v
}

// SaveCredential mã hóa và lưu credential vào SQLite
func (s *Storage) SaveCredential(c *model.Credential) error {
	if c == nil || c.Data == nil {
		return fmt.Errorf("Credential data is missing. Enter the credential fields and try again")
	}
	if s.vault == nil {
		return fmt.Errorf("The credential vault is unavailable. Restart Deskmation and try again")
	}
	now := time.Now()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now

	rawBytes, err := json.Marshal(c.Data)
	if err != nil {
		return fmt.Errorf("Storage operation failed: %w", err)
	}
	encrypted, err := s.vault.Encrypt(rawBytes)
	if err != nil {
		return fmt.Errorf("Storage operation failed: %w", err)
	}
	c.DataEncrypted = encrypted

	query := `
	INSERT INTO credentials (id, name, type, data_encrypted, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		type = excluded.type,
		data_encrypted = excluded.data_encrypted,
		updated_at = excluded.updated_at;
	`
	_, err = s.db.Exec(query, c.ID, c.Name, c.Type, c.DataEncrypted, c.CreatedAt, c.UpdatedAt)
	return err
}

// GetCredential lấy và giải mã một credential theo ID
func (s *Storage) GetCredential(id string) (*model.Credential, error) {
	row := s.db.QueryRow("SELECT id, name, type, data_encrypted, created_at, updated_at FROM credentials WHERE id = ?", id)
	var c model.Credential
	if err := row.Scan(&c.ID, &c.Name, &c.Type, &c.DataEncrypted, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("Credential '%s' does not exist", id)
		}
		return nil, err
	}

	if s.vault == nil {
		return nil, fmt.Errorf("The credential vault is unavailable. Restart Deskmation and try again")
	}
	decryptedBytes, err := s.vault.Decrypt(c.DataEncrypted)
	if err != nil {
		return nil, fmt.Errorf("Credential data could not be read. Restore the original vault key: %w", err)
	}
	if err := json.Unmarshal(decryptedBytes, &c.Data); err != nil || c.Data == nil {
		return nil, fmt.Errorf("Credential data is invalid. Restore this credential from a backup")
	}

	return &c, nil
}

// ListCredentials liệt kê danh sách tóm tắt credentials (không để lộ dữ liệu mật)
func (s *Storage) ListCredentials() ([]*model.CredentialSummary, error) {
	rows, err := s.db.Query("SELECT id, name, type, created_at, updated_at FROM credentials ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.CredentialSummary
	for rows.Next() {
		var item model.CredentialSummary
		if err := rows.Scan(&item.ID, &item.Name, &item.Type, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &item)
	}
	return list, rows.Err()
}

// DeleteCredential xóa credential theo ID
func (s *Storage) DeleteCredential(id string) error {
	_, err := s.db.Exec("DELETE FROM credentials WHERE id = ?", id)
	return err
}

// SaveWorkflow lưu hoặc cập nhật một workflow
func (s *Storage) SaveWorkflow(wf *model.Workflow) error {
	dataBytes, err := json.Marshal(wf)
	if err != nil {
		return fmt.Errorf("Storage operation failed: %w", err)
	}

	activeInt := 0
	if wf.Active {
		activeInt = 1
	}

	now := time.Now()
	if wf.CreatedAt.IsZero() {
		wf.CreatedAt = now
	}
	wf.UpdatedAt = now

	query := `
	INSERT INTO workflows (id, name, active, data_json, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		active = excluded.active,
		data_json = excluded.data_json,
		updated_at = excluded.updated_at;
	`
	_, err = s.db.Exec(query, wf.ID, wf.Name, activeInt, string(dataBytes), wf.CreatedAt, wf.UpdatedAt)
	return err
}

// GetWorkflow lấy workflow theo ID
func (s *Storage) GetWorkflow(id string) (*model.Workflow, error) {
	row := s.db.QueryRow("SELECT data_json FROM workflows WHERE id = ?", id)
	var dataJSON string
	if err := row.Scan(&dataJSON); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("Workflow '%s' does not exist", id)
		}
		return nil, err
	}

	var wf model.Workflow
	if err := json.Unmarshal([]byte(dataJSON), &wf); err != nil {
		return nil, fmt.Errorf("Storage operation failed: %w", err)
	}
	return &wf, nil
}

// ListWorkflows lấy danh sách tóm tắt tất cả workflows
func (s *Storage) ListWorkflows() ([]*model.Workflow, error) {
	rows, err := s.db.Query("SELECT data_json FROM workflows ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Workflow
	for rows.Next() {
		var dataJSON string
		if err := rows.Scan(&dataJSON); err != nil {
			return nil, err
		}
		var wf model.Workflow
		if err := json.Unmarshal([]byte(dataJSON), &wf); err != nil {
			return nil, fmt.Errorf("Workflow data could not be read: %w", err)
		}
		list = append(list, &wf)
	}
	return list, rows.Err()
}

// DeleteWorkflow removes a workflow by its ID
func (s *Storage) DeleteWorkflow(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM workflows WHERE id = ?", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM imap_cursors WHERE workflow_id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Storage) GetIMAPCursor(workflowID, nodeID string) (model.IMAPCursor, error) {
	var cursor model.IMAPCursor
	err := s.db.QueryRow("SELECT identity, uid_validity, uid FROM imap_cursors WHERE workflow_id = ? AND node_id = ?", workflowID, nodeID).Scan(&cursor.Identity, &cursor.UIDValidity, &cursor.UID)
	if err == sql.ErrNoRows {
		return cursor, nil
	}
	return cursor, err
}

func (s *Storage) SaveIMAPCursor(workflowID, nodeID string, cursor model.IMAPCursor) error {
	_, err := s.db.Exec("INSERT INTO imap_cursors (workflow_id, node_id, identity, uid_validity, uid) VALUES (?, ?, ?, ?, ?) ON CONFLICT(workflow_id, node_id) DO UPDATE SET identity=excluded.identity, uid_validity=excluded.uid_validity, uid=excluded.uid", workflowID, nodeID, cursor.Identity, cursor.UIDValidity, cursor.UID)
	return err
}

// SaveExecution lưu lại lịch sử một lần thực thi
func (s *Storage) SaveExecution(res *model.ExecutionResult) error {
	dataBytes, err := json.Marshal(res)
	if err != nil {
		return fmt.Errorf("Storage operation failed: %w", err)
	}

	query := `
	INSERT INTO executions (id, workflow_id, status, data_json, started_at, finished_at)
	VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err = s.db.Exec(query, res.ExecutionID, res.WorkflowID, res.Status, string(dataBytes), res.StartedAt, res.FinishedAt)
	return err
}

// ListExecutions returns execution summaries ordered by start time
func (s *Storage) ListExecutions(limit int) ([]*model.ExecutionSummary, error) {
	if limit <= 0 {
		limit = 100
	}

	query := `
	SELECT e.id, e.workflow_id, COALESCE(w.name, ''), e.status, e.started_at, e.finished_at
	FROM executions e
	LEFT JOIN workflows w ON e.workflow_id = w.id
	ORDER BY e.started_at DESC
	LIMIT ?
	`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.ExecutionSummary
	for rows.Next() {
		var item model.ExecutionSummary
		if err := rows.Scan(&item.ExecutionID, &item.WorkflowID, &item.WorkflowName, &item.Status, &item.StartedAt, &item.FinishedAt); err != nil {
			return nil, err
		}
		item.DurationMs = item.FinishedAt.Sub(item.StartedAt).Milliseconds()
		list = append(list, &item)
	}
	return list, rows.Err()
}

// GetExecution returns the full execution result by ID
func (s *Storage) GetExecution(id string) (*model.ExecutionResult, error) {
	row := s.db.QueryRow("SELECT data_json FROM executions WHERE id = ?", id)
	var dataJSON string
	if err := row.Scan(&dataJSON); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("execution '%s' not found", id)
		}
		return nil, err
	}

	var res model.ExecutionResult
	if err := json.Unmarshal([]byte(dataJSON), &res); err != nil {
		return nil, fmt.Errorf("error deserializing execution result: %w", err)
	}
	return &res, nil
}

// ClearExecutions deletes all execution history records
func (s *Storage) ClearExecutions() error {
	_, err := s.db.Exec("DELETE FROM executions")
	return err
}

// Close đóng kết nối SQLite
func (s *Storage) Close() error {
	return s.db.Close()
}
