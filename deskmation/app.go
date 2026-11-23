package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/database"
	"deskmation/internal/execution"
	"deskmation/internal/lifecycle"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"deskmation/internal/trigger"
	"deskmation/internal/vault"
	"github.com/pkg/browser"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx                context.Context
	startupErr         error
	execution          *execution.Service
	storage            *storage.Storage
	triggers           *trigger.Manager
	mu                 sync.Mutex
	notificationMu     sync.Mutex
	notificationsReady bool
}

// NewApp creates a new App application struct
func NewApp() *App {
	app := &App{execution: execution.NewService(core.NewEngine(nodes.DefaultRegistry()), nil)}
	app.startupErr = app.initialize()
	return app
}

func (a *App) initialize() error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("The application folder is unavailable. Check the system configuration and restart Deskmation: %w", err)
	}
	appDir := filepath.Join(configDir, "Deskmation")
	if err := os.MkdirAll(appDir, 0700); err != nil {
		return fmt.Errorf("The application folder could not be created. Check its permissions and restart Deskmation: %w", err)
	}

	dbPath := filepath.Join(appDir, "deskmation.db")
	vaultKeyPath := filepath.Join(appDir, ".vault.key")
	if _, err := os.Stat(dbPath); err == nil {
		if _, err := os.Stat(vaultKeyPath); err != nil {
			return fmt.Errorf("The vault key is unavailable. Restore the original key file and restart Deskmation: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("The database is unavailable. Check its permissions and restart Deskmation: %w", err)
	}

	v, err := vault.NewVaultWithKeyFile(vaultKeyPath)
	if err != nil {
		return fmt.Errorf("The credential vault could not be opened. Check the original key file and restart Deskmation: %w", err)
	}

	store, err := storage.NewStorage(dbPath)
	if err != nil {
		return fmt.Errorf("The database could not be opened. Check the application folder and restart Deskmation: %w", err)
	}
	store.SetVault(v)
	a.execution = execution.NewService(core.NewEngine(nodes.DefaultRegistry()), store)
	a.storage = store
	a.triggers = trigger.NewManager(a.execution, store, os.Getenv("DESKMATION_WEBHOOK_ADDR"))
	return nil
}

func (a *App) GetStartupError() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.startupErr != nil {
		return a.startupErr.Error()
	}
	return ""
}

func (a *App) GetWebhookBaseURL() string { return a.execution.WebhookBaseURL() }

func (a *App) CleanupBinaryFiles(days int) (int, error) {
	if a.storage == nil {
		return 0, fmt.Errorf("Storage is unavailable")
	}
	if days < 1 || days > 365 {
		return 0, fmt.Errorf("Use a retention period from 1 to 365 days")
	}
	return a.storage.PruneBinaryFiles(time.Duration(days) * 24 * time.Hour)
}

func (a *App) ListDataTables() ([]model.DataTable, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	return a.storage.ListDataTables()
}
func (a *App) SaveDataTable(table model.DataTable) (model.DataTable, error) {
	if a.storage == nil {
		return table, fmt.Errorf("Storage is unavailable")
	}
	return a.storage.SaveDataTable(table)
}
func (a *App) DeleteDataTable(id string) error {
	if a.storage == nil {
		return fmt.Errorf("Storage is unavailable")
	}
	return a.storage.DeleteDataTable(id)
}
func (a *App) RunDataTable(request model.DataTableRequest) ([]model.DataRow, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	return a.storage.RunDataTable(request)
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	_ = a.initializeNotifications()
	a.execution.SetNodeNotifier(func(requestID string, result model.NodeExecutionResult) {
		counts := make([]int, len(result.Data))
		for index, items := range result.Data {
			counts[index] = len(items)
		}
		runtime.EventsEmit(ctx, "execution:node", requestID, result.NodeID, result.Status, counts, result.WaitingUntil)
	})
	if a.GetStartupError() != "" {
		return
	}
	if a.triggers != nil {
		a.triggers.SetNotifier(func(title, msg string) {
			_ = a.Notify(title, msg)
		})
		err := a.triggers.Start(ctx)
		if err != nil {
			a.mu.Lock()
			a.startupErr = fmt.Errorf("The webhook server could not start. Check its address and restart Deskmation: %w", err)
			a.mu.Unlock()
		}
	}
	if a.GetStartupError() == "" {
		if err := a.execution.Start(ctx); err != nil {
			a.mu.Lock()
			a.startupErr = fmt.Errorf("Waiting executions could not be restored: %w", err)
			a.mu.Unlock()
		}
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
	if err := a.initializeNotifications(); err != nil {
		return err
	}
	authorized, err := notificationAuthorization(a.ctx)
	if err != nil {
		return fmt.Errorf("Notification permissions could not be checked. Check the system notification settings: %w", err)
	}
	if !authorized {
		authorized, err = requestNotificationAuthorization(a.ctx)
		if err != nil {
			return fmt.Errorf("Notification permission could not be requested. Check the system notification settings: %w", err)
		}
		if !authorized {
			return fmt.Errorf("Notifications are disabled. Allow notifications for Deskmation in system settings.")
		}
	}
	a.notificationMu.Lock()
	defer a.notificationMu.Unlock()
	if !a.notificationsReady {
		return fmt.Errorf("The notification service has stopped. Reopen Deskmation and try again.")
	}
	if err := sendNotification(a.ctx, runtime.NotificationOptions{Title: title, Body: message}); err != nil {
		return fmt.Errorf("Notification could not be sent. Check the system notification settings: %w", err)
	}
	return nil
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
	_ = a.execution.Stop(ctx)
	if a.triggers != nil {
		_ = a.triggers.Stop(ctx)
	}
	a.notificationMu.Lock()
	if a.notificationsReady {
		runtime.CleanupNotifications(ctx)
		a.notificationsReady = false
	}
	a.notificationMu.Unlock()
}

func (a *App) CancelSavedExecution(id string) error { return a.execution.CancelSavedExecution(id) }

// GetAvailableNodes trả về danh mục node cho UI Sidebar
func (a *App) GetAvailableNodes() []nodes.NodeDescriptor {
	return nodes.DefaultRegistry().ListDescriptors()
}

// GetCredentialTypes trả về danh sách các loại Credentials được hỗ trợ
func (a *App) GetCredentialTypes() []model.CredentialTypeDescriptor {
	return model.CredentialTypes()
}

// ListCredentials lấy danh sách tóm tắt credentials cho UI
func (a *App) ListCredentials() ([]*model.CredentialSummary, error) {
	if a.storage != nil {
		return a.storage.ListCredentials()
	}
	return nil, fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
}

// GetCredential lấy chi tiết credential (kèm data đã giải mã)
func (a *App) GetCredential(id string) (*model.Credential, error) {
	if a.storage != nil {
		return a.storage.GetCredential(id)
	}
	return nil, fmt.Errorf("Storage is unavailable")
}

func (a *App) TestDatabaseConnection(credential *model.Credential) error {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return database.Test(ctx, credential)
}

func (a *App) GetNodeDatabaseConnection(current *model.Node) (*model.Credential, error) {
	if current == nil {
		return nil, fmt.Errorf("Select a database node to save its connection.")
	}
	var saved *model.Credential
	kind := database.CredentialType(current.Type)
	mode, _ := current.Parameters["connectionMode"].(string)
	if id := current.Credentials[kind]; id != "" && mode != "url" && mode != "fields" {
		if a.storage == nil {
			return nil, fmt.Errorf("Connection storage is unavailable. Restart Deskmation.")
		}
		var err error
		saved, err = a.storage.GetCredential(id)
		if err != nil {
			return nil, fmt.Errorf("The saved connection is unavailable. Select an existing connection.")
		}
	}
	return database.FromNode(current, saved)
}

// SaveCredential lưu hoặc cập nhật credential
func (a *App) SaveCredential(c *model.Credential) error {
	if a.storage != nil {
		return a.storage.SaveCredential(c)
	}
	return fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
}

// DeleteCredential xóa credential theo ID
func (a *App) DeleteCredential(id string) error {
	if a.storage != nil {
		return a.storage.DeleteCredential(id)
	}
	return fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
}

// GetDefaultWorkflow trả về 1 workflow mẫu ban đầu (hoặc tải từ DB nếu đã có)
func (a *App) GetDefaultWorkflow() (*model.Workflow, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
	}
	list, err := a.storage.ListWorkflows()
	if err != nil {
		return nil, err
	}
	if len(list) > 0 {
		return list[0], nil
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

	if err := a.storage.SaveWorkflow(defaultWf); err != nil {
		return nil, err
	}
	return defaultWf, nil
}

// SaveWorkflow lưu trữ workflow vào SQLite và reload background triggers
func (a *App) SaveWorkflow(wf *model.Workflow) error {
	if a.storage == nil {
		return fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
	}
	if err := a.storage.SaveWorkflow(wf); err != nil {
		return err
	}
	if a.triggers != nil {
		a.triggers.ReloadWorkflows()
	}
	return nil
}

func (a *App) SaveDraft(wf *model.Workflow) (*model.Workflow, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	if err := a.storage.SaveDraft(wf); err != nil {
		return nil, err
	}
	return wf, nil
}

func (a *App) PublishWorkflow(id, version string) (*model.Workflow, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	wf, err := a.storage.GetWorkflow(id)
	if err != nil {
		return nil, err
	}
	if err := a.execution.ValidateWorkflow(wf); err != nil {
		return nil, err
	}
	if wf.Active && wf.VersionID == version && wf.PublishedVersionID == version {
		return wf, nil
	}
	wf, err = a.storage.PublishWorkflow(id, version)
	if err == nil && a.triggers != nil {
		a.triggers.ReloadWorkflows()
	}
	return wf, err
}

func (a *App) SetWorkflowActive(id string, active bool) (*model.Workflow, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	if active {
		wf, err := a.storage.GetWorkflow(id)
		if err != nil {
			return nil, err
		}
		return a.PublishWorkflow(id, wf.VersionID)
	}
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	wf, err := a.storage.SetWorkflowActive(id, false)
	if err == nil && a.triggers != nil {
		a.triggers.ReloadWorkflows()
	}
	return wf, err
}

func (a *App) ListWorkflowVersions(id string) ([]model.WorkflowVersion, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	return a.storage.ListWorkflowVersions(id)
}

func (a *App) GetWorkflowVersion(id, version string) (*model.Workflow, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	return a.storage.GetWorkflowVersion(id, version)
}

func (a *App) RestoreWorkflowVersion(id, version string) (*model.Workflow, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	return a.storage.RestoreWorkflowVersion(id, version)
}

func (a *App) LoadExecution(id string) (*model.ExecutionResult, error) {
	return a.execution.LoadExecution(id)
}

func (a *App) RetryExecution(id string, useCurrent bool, requestID string) (*model.ExecutionResult, error) {
	return a.execution.RetryExecution(id, useCurrent, requestID)
}

func (a *App) PreviewExpression(request execution.ExpressionPreviewRequest) execution.ExpressionPreview {
	return a.execution.PreviewExpression(request)
}

// ListWorkflows lấy danh sách tất cả workflows từ SQLite
func (a *App) ListWorkflows() ([]*model.Workflow, error) {
	if a.storage != nil {
		return a.storage.ListWorkflows()
	}
	return nil, fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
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
	if a.storage == nil {
		return fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
	}
	if err := a.storage.DeleteWorkflow(id); err != nil {
		return err
	}
	if a.triggers != nil {
		a.triggers.ReloadWorkflows()
	}
	return nil
}

// ListExecutions returns the execution history summaries
func (a *App) ListExecutions(limit int) ([]*model.ExecutionSummary, error) {
	if a.storage != nil {
		return a.storage.ListExecutions(limit)
	}
	return nil, fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
}

// GetExecution returns the full execution record by ID
func (a *App) GetExecution(id string) (*model.ExecutionResult, error) {
	if a.storage != nil {
		return a.storage.GetExecution(id)
	}
	return nil, fmt.Errorf("storage not ready")
}

func (a *App) GetExecutionState(id string) (*model.ExecutionState, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("Storage is unavailable")
	}
	return a.storage.GetExecutionState(id)
}

// ClearExecutions purges all execution history
func (a *App) ClearExecutions() error {
	if a.storage != nil {
		if err := a.storage.ClearExecutions(); err != nil {
			return err
		}
		_, err := a.storage.PruneBinaryFiles(7 * 24 * time.Hour)
		return err
	}
	return fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
}

func (a *App) RunWorkflow(wf *model.Workflow) (*model.ExecutionResult, error) {
	if message := a.GetStartupError(); message != "" {
		return nil, fmt.Errorf("%s", message)
	}
	return a.execution.RunWorkflow(wf)
}
func (a *App) RunWorkflowWithRequest(wf *model.Workflow, requestID string) (*model.ExecutionResult, error) {
	if message := a.GetStartupError(); message != "" {
		return nil, fmt.Errorf("%s", message)
	}
	return a.execution.RunWorkflowWithRequest(wf, requestID)
}
func (a *App) RunNode(request model.NodeExecutionRequest) (*model.ExecutionResult, error) {
	if message := a.GetStartupError(); message != "" {
		return nil, fmt.Errorf("%s", message)
	}
	return a.execution.RunNode(request)
}
func (a *App) ListenForTrigger(request model.NodeExecutionRequest) (*model.ExecutionResult, error) {
	if message := a.GetStartupError(); message != "" {
		return nil, fmt.Errorf("%s", message)
	}
	return a.execution.ListenForTrigger(request, a.triggers.Listen)
}

func (a *App) ChoosePath(kind string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("The desktop file picker is unavailable")
	}
	switch kind {
	case "directory":
		return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select folder"})
	case "save":
		return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "Select destination"})
	default:
		return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select file"})
	}
}

func (a *App) OpenBinaryFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("The file is unavailable: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("Select a file to open")
	}
	return browser.OpenFile(path)
}

func (a *App) CancelExecution() error { return a.execution.CancelExecution() }
