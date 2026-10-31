package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"deskmation/internal/storage"
)

// App struct
type App struct {
	ctx     context.Context
	engine  *core.Engine
	storage *storage.Storage
}

// NewApp creates a new App application struct
func NewApp() *App {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	dbPath := filepath.Join(configDir, "Deskmation", "deskmation.db")

	store, err := storage.NewStorage(dbPath)
	if err != nil {
		fmt.Printf("[Warning] Không thể mở SQLite tại %s: %v. Fallback in-memory/temp\n", dbPath, err)
		store, _ = storage.NewStorage(filepath.Join(os.TempDir(), "deskmation_fallback.db"))
	}

	return &App{
		engine:  core.NewEngine(nodes.DefaultRegistry()),
		storage: store,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetAvailableNodes trả về danh mục node cho UI Sidebar
func (a *App) GetAvailableNodes() []nodes.NodeDescriptor {
	return nodes.DefaultRegistry().ListDescriptors()
}

// GetDefaultWorkflow trả về 1 workflow mẫu ban đầu (hoặc tải từ DB nếu đã có)
func (a *App) GetDefaultWorkflow() *model.Workflow {
	if a.storage != nil {
		list, err := a.storage.ListWorkflows()
		if err == nil && len(list) > 0 {
			return list[0]
		}
	}

	defaultWf := &model.Workflow{
		ID:        "wf_default",
		Name:      "My First Workflow",
		Active:    false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Nodes: []model.Node{
			{
				ID:          "node_1",
				Name:        "Manual Trigger",
				Type:        "deskmation.manualTrigger",
				TypeVersion: 1,
				Position:    model.Position{X: 100, Y: 220},
				Parameters:  map[string]interface{}{},
			},
			{
				ID:          "node_2",
				Name:        "HTTP Request",
				Type:        "deskmation.httpRequest",
				TypeVersion: 1,
				Position:    model.Position{X: 420, Y: 220},
				Parameters: map[string]interface{}{
					"url":    "https://httpbin.org/json",
					"method": "GET",
				},
			},
			{
				ID:          "node_3",
				Name:        "Check Status",
				Type:        "deskmation.if",
				TypeVersion: 1,
				Position:    model.Position{X: 720, Y: 220},
				Parameters: map[string]interface{}{
					"field":     "statusCode",
					"operation": "equals",
					"value":     "200",
				},
			},
		},
		Connections: model.Connections{
			"node_1": {
				"main": {
					{
						{
							Node:  "node_2",
							Type:  "main",
							Index: 0,
						},
					},
				},
			},
			"node_2": {
				"main": {
					{
						{
							Node:  "node_3",
							Type:  "main",
							Index: 0,
						},
					},
				},
			},
		},
	}

	if a.storage != nil {
		_ = a.storage.SaveWorkflow(defaultWf)
	}

	return defaultWf
}

// SaveWorkflow lưu trữ workflow vào SQLite
func (a *App) SaveWorkflow(wf *model.Workflow) error {
	if a.storage != nil {
		return a.storage.SaveWorkflow(wf)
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

// RunWorkflow thực thi workflow và lưu lại lịch sử
func (a *App) RunWorkflow(wf *model.Workflow) (*model.ExecutionResult, error) {
	result, err := a.engine.Execute(a.ctx, wf)
	if err == nil && a.storage != nil {
		_ = a.storage.SaveExecution(result)
	}
	return result, err
}
