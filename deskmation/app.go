package main

import (
	"context"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

// App struct
type App struct {
	ctx    context.Context
	engine *core.Engine
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		engine: core.NewEngine(nodes.DefaultRegistry()),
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

// GetDefaultWorkflow trả về 1 workflow mẫu ban đầu
func (a *App) GetDefaultWorkflow() *model.Workflow {
	return &model.Workflow{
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
				Position:    model.Position{X: 100, Y: 200},
				Parameters:  map[string]interface{}{},
			},
			{
				ID:          "node_2",
				Name:        "HTTP Request",
				Type:        "deskmation.httpRequest",
				TypeVersion: 1,
				Position:    model.Position{X: 450, Y: 200},
				Parameters: map[string]interface{}{
					"url":    "https://httpbin.org/json",
					"method": "GET",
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
		},
	}
}

// RunWorkflow thực thi workflow và trả về kết quả cho UI
func (a *App) RunWorkflow(wf *model.Workflow) (*model.ExecutionResult, error) {
	return a.engine.Execute(a.ctx, wf)
}
