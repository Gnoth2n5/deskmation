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
			return nil, fmt.Errorf("không thể tạo thư mục lưu trữ: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("không thể mở cơ sở dữ liệu SQLite: %w", err)
	}

	s := &Storage{db: db}
	if err := s.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("khởi tạo schema SQLite thất bại: %w", err)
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
	now := time.Now()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now

	// Mã hóa c.Data sang c.DataEncrypted nếu có Vault
	if s.vault != nil && c.Data != nil {
		rawBytes, err := json.Marshal(c.Data)
		if err != nil {
			return fmt.Errorf("lỗi serialize credential data: %w", err)
		}
		encrypted, err := s.vault.Encrypt(rawBytes)
		if err != nil {
			return fmt.Errorf("lỗi mã hóa AES credential: %w", err)
		}
		c.DataEncrypted = encrypted
	}

	query := `
	INSERT INTO credentials (id, name, type, data_encrypted, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		type = excluded.type,
		data_encrypted = excluded.data_encrypted,
		updated_at = excluded.updated_at;
	`
	_, err := s.db.Exec(query, c.ID, c.Name, c.Type, c.DataEncrypted, c.CreatedAt, c.UpdatedAt)
	return err
}

// GetCredential lấy và giải mã một credential theo ID
func (s *Storage) GetCredential(id string) (*model.Credential, error) {
	row := s.db.QueryRow("SELECT id, name, type, data_encrypted, created_at, updated_at FROM credentials WHERE id = ?", id)
	var c model.Credential
	if err := row.Scan(&c.ID, &c.Name, &c.Type, &c.DataEncrypted, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("credential '%s' không tồn tại", id)
		}
		return nil, err
	}

	// Giải mã DataEncrypted về c.Data nếu có Vault
	if s.vault != nil && c.DataEncrypted != "" {
		decryptedBytes, err := s.vault.Decrypt(c.DataEncrypted)
		if err == nil {
			var data map[string]interface{}
			if err := json.Unmarshal(decryptedBytes, &data); err == nil {
				c.Data = data
			}
		}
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
		if err := rows.Scan(&item.ID, &item.Name, &item.Type, &item.CreatedAt, &item.UpdatedAt); err == nil {
			list = append(list, &item)
		}
	}
	return list, nil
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
		return fmt.Errorf("lỗi serialize workflow JSON: %w", err)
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
			return nil, fmt.Errorf("workflow '%s' không tồn tại", id)
		}
		return nil, err
	}

	var wf model.Workflow
	if err := json.Unmarshal([]byte(dataJSON), &wf); err != nil {
		return nil, fmt.Errorf("lỗi deserialize workflow: %w", err)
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
			continue
		}
		var wf model.Workflow
		if err := json.Unmarshal([]byte(dataJSON), &wf); err == nil {
			list = append(list, &wf)
		}
	}
	return list, nil
}

// DeleteWorkflow removes a workflow by its ID
func (s *Storage) DeleteWorkflow(id string) error {
	_, err := s.db.Exec("DELETE FROM workflows WHERE id = ?", id)
	return err
}

// SaveExecution lưu lại lịch sử một lần thực thi
func (s *Storage) SaveExecution(res *model.ExecutionResult) error {
	dataBytes, err := json.Marshal(res)
	if err != nil {
		return fmt.Errorf("lỗi serialize execution JSON: %w", err)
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
		if err := rows.Scan(&item.ExecutionID, &item.WorkflowID, &item.WorkflowName, &item.Status, &item.StartedAt, &item.FinishedAt); err == nil {
			item.DurationMs = item.FinishedAt.Sub(item.StartedAt).Milliseconds()
			list = append(list, &item)
		}
	}
	return list, nil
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
