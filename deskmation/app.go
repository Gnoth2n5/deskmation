package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/lifecycle"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"deskmation/internal/trigger"
	"deskmation/internal/vault"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx          context.Context
	engine       *core.Engine
	storage      *storage.Storage
	vault        *vault.Vault
	triggers     *trigger.Manager
	cancelMu     sync.Mutex
	activeCancel context.CancelFunc
}

// NewApp creates a new App application struct
func NewApp() *App {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	appDir := filepath.Join(configDir, "Deskmation")
	_ = os.MkdirAll(appDir, 0700)

	dbPath := filepath.Join(appDir, "deskmation.db")
	vaultKeyPath := filepath.Join(appDir, ".vault.key")

	v, err := vault.NewVaultWithKeyFile(vaultKeyPath)
	if err != nil {
		fmt.Printf("[Warning] Không thể tạo vault key: %v. Dùng vault tạm trong RAM\n", err)
		v, _ = vault.NewVault([]byte("deskmation_in_memory_default_32b"))
	}

	store, err := storage.NewStorage(dbPath)
	if err != nil {
		fmt.Printf("[Warning] Không thể mở SQLite tại %s: %v. Fallback in-memory/temp\n", dbPath, err)
		store, _ = storage.NewStorage(filepath.Join(os.TempDir(), "deskmation_fallback.db"))
	}

	if store != nil {
		store.SetVault(v)
	}

	engine := core.NewEngine(nodes.DefaultRegistry())
	if store != nil {
		engine.SetCredentialResolver(store)
	}

	triggers := trigger.NewManager(engine, store, ":5679")

	return &App{
		engine:   engine,
		storage:  store,
		vault:    v,
		triggers: triggers,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.triggers != nil {
		a.triggers.SetNotifier(func(title, msg string) {
			_ = a.Notify(title, msg)
		})
		_ = a.triggers.Start(ctx)
	}
}

// HideWindow ẩn cửa sổ ứng dụng để chạy nền
func (a *App) HideWindow() {
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
}

// ShowWindow hiển thị lại cửa sổ ứng dụng
func (a *App) ShowWindow() {
	if a.ctx != nil {
		runtime.WindowShow(a.ctx)
		runtime.WindowUnminimise(a.ctx)
	}
}

// QuitApp thoát hoàn toàn ứng dụng và dừng các background services
func (a *App) QuitApp() {
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

// Notify gửi thông báo hệ thống desktop
func (a *App) Notify(title, message string) error {
	if a.ctx == nil {
		return nil
	}
	return runtime.SendNotification(a.ctx, runtime.NotificationOptions{
		Title: title,
		Body:  message,
	})
}

// IsAutoStartEnabled kiểm tra ứng dụng có tự khởi động cùng máy tính không
func (a *App) IsAutoStartEnabled() bool {
	return lifecycle.IsAutoStartEnabled()
}

// SetAutoStart bật hoặc tắt chế độ tự khởi động cùng máy tính
func (a *App) SetAutoStart(enable bool) error {
	return lifecycle.SetAutoStart(enable)
}

// shutdown is called when the app closes
func (a *App) shutdown(ctx context.Context) {
	if a.triggers != nil {
		_ = a.triggers.Stop(ctx)
	}
}

// GetAvailableNodes trả về danh mục node cho UI Sidebar
func (a *App) GetAvailableNodes() []nodes.NodeDescriptor {
	return nodes.DefaultRegistry().ListDescriptors()
}

// GetCredentialTypes trả về danh sách các loại Credentials được hỗ trợ
func (a *App) GetCredentialTypes() []model.CredentialTypeDescriptor {
	return []model.CredentialTypeDescriptor{
		{
			Type:        "httpBearerAuth",
			DisplayName: "Bearer Token (JWT / API Token)",
			Description: "Xác thực qua header Authorization: Bearer <token>",
			Properties: []model.PropertyDefinition{
				{
					Name:        "token",
					DisplayName: "Bearer Token",
					Type:        "string",
					Placeholder: "Bearer token hoặc API key bí mật...",
					Required:    true,
				},
			},
		},
		{
			Type:        "httpHeaderAuth",
			DisplayName: "Header Auth (Custom API Key)",
			Description: "Xác thực qua custom header, ví dụ: X-API-KEY: secret",
			Properties: []model.PropertyDefinition{
				{
					Name:        "name",
					DisplayName: "Header Name",
					Type:        "string",
					Default:     "X-API-KEY",
					Placeholder: "X-API-KEY, Authorization, v.v.",
					Required:    true,
				},
				{
					Name:        "value",
					DisplayName: "Header Value",
					Type:        "string",
					Placeholder: "Giá trị bí mật của token",
					Required:    true,
				},
			},
		},
		{
			Type:        "httpBasicAuth",
			DisplayName: "Basic Auth",
			Description: "Xác thực qua tài khoản và mật khẩu cơ bản",
			Properties: []model.PropertyDefinition{
				{
					Name:        "user",
					DisplayName: "Username",
					Type:        "string",
					Required:    true,
				},
				{
					Name:        "password",
					DisplayName: "Password",
					Type:        "string",
					Required:    true,
				},
			},
		},
	}
}

// ListCredentials lấy danh sách tóm tắt credentials cho UI
func (a *App) ListCredentials() ([]*model.CredentialSummary, error) {
	if a.storage != nil {
		return a.storage.ListCredentials()
	}
	return []*model.CredentialSummary{}, nil
}

// GetCredential lấy chi tiết credential (kèm data đã giải mã)
func (a *App) GetCredential(id string) (*model.Credential, error) {
	if a.storage != nil {
		return a.storage.GetCredential(id)
	}
	return nil, fmt.Errorf("storage chưa sẵn sàng")
}

// SaveCredential lưu hoặc cập nhật credential
func (a *App) SaveCredential(c *model.Credential) error {
	if a.storage != nil {
		return a.storage.SaveCredential(c)
	}
	return nil
}

// DeleteCredential xóa credential theo ID
func (a *App) DeleteCredential(id string) error {
	if a.storage != nil {
		return a.storage.DeleteCredential(id)
	}
	return nil
}

// GetDefaultWorkflow trả về 1 workflow mẫu ban đầu (hoặc tải từ DB nếu đã có)
func (a *App) GetDefaultWorkflow() *model.Workflow {
	if a.storage != nil {
		list, err := a.storage.ListWorkflows()
		if err == nil && len(list) > 0 {
			return list[0]
		}
	}

	now := time.Now()
	defaultWf := &model.Workflow{
		ID:        "wf_default",
		Name:      "My First Workflow",
		CreatedAt: now,
		UpdatedAt: now,
		Nodes: []model.Node{
			{ID: "node_1", Name: "Manual Trigger", Type: "deskmation.manualTrigger", TypeVersion: 1, Position: model.Position{X: 100, Y: 220}, Parameters: map[string]interface{}{}},
			{ID: "node_2", Name: "HTTP Request", Type: "deskmation.httpRequest", TypeVersion: 1, Position: model.Position{X: 420, Y: 220}, Parameters: map[string]interface{}{"url": "https://httpbin.org/json", "method": "GET"}},
		},
		Connections: model.Connections{
			"node_1": {"main": {{{Node: "node_2", Type: "main"}}}},
		},
	}

	if a.storage != nil {
		_ = a.storage.SaveWorkflow(defaultWf)
	}

	return defaultWf
}

// SaveWorkflow lưu trữ workflow vào SQLite và reload background triggers
func (a *App) SaveWorkflow(wf *model.Workflow) error {
	if a.storage != nil {
		if err := a.storage.SaveWorkflow(wf); err != nil {
			return err
		}
		if a.triggers != nil {
			a.triggers.ReloadWorkflows()
		}
	}
	return nil
}

// ListWorkflows lấy danh sách tất cả workflows từ SQLite
func (a *App) ListWorkflows() ([]*model.Workflow, error) {
	if a.storage != nil {
		return a.storage.ListWorkflows()
	}
	return []*model.Workflow{}, nil
}

// GetWorkflow retrieves a workflow by ID
func (a *App) GetWorkflow(id string) (*model.Workflow, error) {
	if a.storage != nil {
		return a.storage.GetWorkflow(id)
	}
	return nil, fmt.Errorf("storage not ready")
}

// DeleteWorkflow removes a workflow from SQLite and reloads background triggers
func (a *App) DeleteWorkflow(id string) error {
	if a.storage != nil {
		if err := a.storage.DeleteWorkflow(id); err != nil {
			return err
		}
		if a.triggers != nil {
			a.triggers.ReloadWorkflows()
		}
	}
	return nil
}

// ListExecutions returns the execution history summaries
func (a *App) ListExecutions(limit int) ([]*model.ExecutionSummary, error) {
	if a.storage != nil {
		return a.storage.ListExecutions(limit)
	}
	return []*model.ExecutionSummary{}, nil
}

// GetExecution returns the full execution record by ID
func (a *App) GetExecution(id string) (*model.ExecutionResult, error) {
	if a.storage != nil {
		return a.storage.GetExecution(id)
	}
	return nil, fmt.Errorf("storage not ready")
}

// ClearExecutions purges all execution history
func (a *App) ClearExecutions() error {
	if a.storage != nil {
		return a.storage.ClearExecutions()
	}
	return nil
}

// RunWorkflow thực thi workflow với timeout 120s và hỗ trợ hủy luồng (cancellation)
func (a *App) RunWorkflow(wf *model.Workflow) (*model.ExecutionResult, error) {
	runCtx, cancel := context.WithTimeout(context.Background(), 120*time.Second)

	a.cancelMu.Lock()
	a.activeCancel = cancel
	a.cancelMu.Unlock()

	defer func() {
		cancel()
		a.cancelMu.Lock()
		a.activeCancel = nil
		a.cancelMu.Unlock()
	}()

	result, err := a.engine.Execute(runCtx, wf)
	if err == nil && a.storage != nil && result != nil {
		_ = a.storage.SaveExecution(result)
	}
	return result, err
}

// CancelExecution dừng lượt chạy workflow đang diễn ra
func (a *App) CancelExecution() error {
	a.cancelMu.Lock()
	defer a.cancelMu.Unlock()
	if a.activeCancel != nil {
		a.activeCancel()
		return nil
	}
	return fmt.Errorf("không có workflow nào đang chạy")
}
