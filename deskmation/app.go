package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/lifecycle"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
	"deskmation/internal/trigger"
	"deskmation/internal/vault"
	"github.com/pkg/browser"
	"github.com/tiendc/go-deepcopy"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx              context.Context
	startupErr       error
	engine           *core.Engine
	storage          *storage.Storage
	vault            *vault.Vault
	triggers         *trigger.Manager
	cancelMu         sync.Mutex
	activeCancel     context.CancelFunc
	lastExecution    *model.ExecutionResult
	inputSignatures  map[string]string
	outputSignatures map[string]string
}

// NewApp creates a new App application struct
func NewApp() *App {
	app := &App{engine: core.NewEngine(nodes.DefaultRegistry())}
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
	a.engine.SetCredentialResolver(store)
	a.engine.SetWorkflowStore(store)
	a.storage, a.vault = store, v
	a.triggers = trigger.NewManager(a.engine, store, os.Getenv("DESKMATION_WEBHOOK_ADDR"))
	return nil
}

func (a *App) GetStartupError() string {
	a.cancelMu.Lock()
	defer a.cancelMu.Unlock()
	if a.startupErr != nil {
		return a.startupErr.Error()
	}
	return ""
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.GetStartupError() != "" {
		return
	}
	if a.triggers != nil {
		a.triggers.SetNotifier(func(title, msg string) {
			_ = a.Notify(title, msg)
		})
		err := a.triggers.Start(ctx)
		if err != nil {
			a.cancelMu.Lock()
			a.startupErr = fmt.Errorf("The webhook server could not start. Check its address and restart Deskmation: %w", err)
			a.cancelMu.Unlock()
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
	_ = a.CancelExecution()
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

// ClearExecutions purges all execution history
func (a *App) ClearExecutions() error {
	if a.storage != nil {
		return a.storage.ClearExecutions()
	}
	return fmt.Errorf("Storage is unavailable. Restart Deskmation and try again")
}

// RunWorkflow thực thi workflow với timeout 120s và hỗ trợ hủy luồng (cancellation)
func (a *App) RunWorkflow(wf *model.Workflow) (*model.ExecutionResult, error) {
	if wf == nil {
		return nil, fmt.Errorf("Workflow is required")
	}
	return a.run(wf, core.RunOptions{Manual: true}, wf.ID, nil)
}

func (a *App) RunWorkflowWithRequest(wf *model.Workflow, requestID string) (*model.ExecutionResult, error) {
	return a.run(wf, core.RunOptions{Manual: true}, requestID, nil)
}

func (a *App) RunNode(request model.NodeExecutionRequest) (*model.ExecutionResult, error) {
	if request.NodeID == "" || request.Workflow == nil {
		return nil, fmt.Errorf("Select a node to execute")
	}
	a.cancelMu.Lock()
	cached := a.lastExecution
	cachedSignature := a.inputSignatures[request.NodeID]
	cachedOutputSignatures := maps.Clone(a.outputSignatures)
	if request.SourceExecutionID == "" {
		cached = nil
	}
	a.cancelMu.Unlock()
	if request.SourceExecutionID != "" {
		if cached == nil || cached.ExecutionID != request.SourceExecutionID || cached.WorkflowID != request.Workflow.ID {
			return nil, fmt.Errorf("Run previous nodes to refresh the execution data")
		}
		if !request.RunPrevious {
			signatures, _, err := a.engine.ExecutionSignatures(request.Workflow)
			if err != nil {
				return nil, err
			}
			if signature, exists := signatures[request.NodeID]; !exists || signature != cachedSignature {
				return nil, fmt.Errorf("Run previous nodes to refresh this node's input")
			}
		}

		request.PreviousOutputs = map[string][][]model.Item{}
		_, outputSignatures, err := a.engine.ExecutionSignatures(request.Workflow)
		if err != nil {
			return nil, err
		}
		reusable := map[string]bool{}
		var canReuse func(string) bool
		canReuse = func(id string) bool {
			if valid, checked := reusable[id]; checked {
				return valid
			}
			result, exists := cached.NodeResults[id]
			if !exists || result.Status != "success" || cachedOutputSignatures[id] != outputSignatures[id] {
				reusable[id] = false
				return false
			}
			for _, source := range result.InputSources {
				output := cached.NodeResults[source.NodeID].Data
				if !canReuse(source.NodeID) || source.OutputIndex < 0 || source.OutputIndex >= len(output) || !reflect.DeepEqual(source.Data, output[source.OutputIndex]) {
					reusable[id] = false
					return false
				}
			}
			reusable[id] = true
			return true
		}
		for _, current := range request.Workflow.Nodes {
			if result, exists := cached.NodeResults[current.ID]; exists && canReuse(current.ID) {
				request.PreviousOutputs[current.ID] = result.Data
			}
		}
		if !request.RunPrevious {
			previous, exists := cached.NodeResults[request.NodeID]
			if !exists {
				return nil, fmt.Errorf("Run previous nodes to load this node's input")
			}
			for _, source := range previous.InputSources {
				output := cached.NodeResults[source.NodeID].Data
				if source.OutputIndex >= len(output) || !reflect.DeepEqual(source.Data, output[source.OutputIndex]) {
					return nil, fmt.Errorf("Run previous nodes to refresh this node's input")
				}
			}
			request.InputData, request.InputSources = previous.InputData, previous.InputSources
		}
	}
	result, err := a.run(request.Workflow, core.RunOptions{NodeID: request.NodeID, InputData: request.InputData, PreviousOnly: request.RunPrevious, Manual: true, SeedOutputs: request.PreviousOutputs, InputSources: request.InputSources}, request.RequestID, cached)
	return result, err
}

func (a *App) run(wf *model.Workflow, options core.RunOptions, requestID string, prior *model.ExecutionResult) (*model.ExecutionResult, error) {
	options.OnNode = func(result model.NodeExecutionResult) {
		if a.ctx != nil {
			counts := make([]int, len(result.Data))
			for index, items := range result.Data {
				counts[index] = len(items)
			}
			runtime.EventsEmit(a.ctx, "execution:node", requestID, result.NodeID, result.Status, counts, result.WaitingUntil)
		}
	}
	return a.execute(wf, prior, func(ctx context.Context) (*model.ExecutionResult, error) {
		return a.engine.Run(ctx, wf, options)
	})
}

func (a *App) ListenForTrigger(request model.NodeExecutionRequest) (*model.ExecutionResult, error) {
	if _, _, err := a.engine.ExecutionSignatures(request.Workflow); err != nil {
		return nil, err
	}
	return a.execute(request.Workflow, nil, func(ctx context.Context) (*model.ExecutionResult, error) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "execution:node", request.RequestID, request.NodeID, "waiting")
		}
		items, err := a.triggers.Listen(ctx, request.Workflow, request.NodeID)
		if err != nil {
			status := "error"
			if ctx.Err() != nil {
				status = "cancelled"
			}
			return &model.ExecutionResult{ExecutionID: fmt.Sprintf("exec_%d", time.Now().UnixNano()), WorkflowID: request.Workflow.ID, Status: status, Error: err.Error(), StartedAt: time.Now(), FinishedAt: time.Now(), NodeResults: map[string]model.NodeExecutionResult{request.NodeID: {NodeID: request.NodeID, Status: status, Error: err.Error(), InputData: []model.Item{}}}}, nil
		}
		return a.engine.Run(ctx, request.Workflow, core.RunOptions{NodeID: request.NodeID, TriggerData: items, Manual: true})
	})
}

func (a *App) execute(wf *model.Workflow, prior *model.ExecutionResult, action func(context.Context) (*model.ExecutionResult, error)) (*model.ExecutionResult, error) {
	if message := a.GetStartupError(); message != "" {
		return nil, fmt.Errorf("%s", message)
	}
	if wf == nil {
		return nil, fmt.Errorf("Workflow is required")
	}
	var snapshot *model.Workflow
	if err := deepcopy.Copy(&snapshot, wf); err != nil {
		return nil, fmt.Errorf("Workflow data could not be copied: %w", err)
	}
	runCtx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	a.cancelMu.Lock()
	if a.activeCancel != nil {
		a.cancelMu.Unlock()
		cancel()
		return nil, fmt.Errorf("An execution is already running")
	}
	a.activeCancel = cancel
	a.cancelMu.Unlock()
	defer func() { cancel(); a.cancelMu.Lock(); a.activeCancel = nil; a.cancelMu.Unlock() }()
	result, err := action(runCtx)
	if result == nil {
		return nil, err
	}
	a.cancelMu.Lock()
	cache := *result
	cache.NodeResults = map[string]model.NodeExecutionResult{}
	if prior != nil {
		for id, value := range prior.NodeResults {
			cache.NodeResults[id] = value
		}
	}
	for id, value := range result.NodeResults {
		cache.NodeResults[id] = value
	}
	a.lastExecution = &cache
	if prior == nil {
		a.inputSignatures = map[string]string{}
		a.outputSignatures = map[string]string{}
	}
	signatures, outputSignatures, _ := a.engine.ExecutionSignatures(snapshot)
	for id := range result.NodeResults {
		a.inputSignatures[id] = signatures[id]
		if result.NodeResults[id].Status != "ready" {
			a.outputSignatures[id] = outputSignatures[id]
		}
	}
	a.cancelMu.Unlock()
	if a.storage != nil {
		if saveErr := a.storage.SaveExecution(result); saveErr != nil {
			result.Error += " Execution history could not be saved: " + saveErr.Error()
		}
	}
	return result, nil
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

// CancelExecution dừng lượt chạy workflow đang diễn ra
func (a *App) CancelExecution() error {
	a.cancelMu.Lock()
	defer a.cancelMu.Unlock()
	if a.activeCancel != nil {
		a.activeCancel()
		return nil
	}
	return fmt.Errorf("No workflow is running")
}
