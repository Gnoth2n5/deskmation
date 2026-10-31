package model

import (
	"sync"
)

// ExecutionContext lưu trữ trạng thái chạy và dữ liệu đầu ra của các node
type ExecutionContext struct {
	mu          sync.RWMutex
	Workflow    *Workflow
	NodeOutputs map[string][]Item // map[NodeID] -> []Item
	Variables   map[string]interface{}
}

// NewExecutionContext khởi tạo context mới cho lượt chạy
func NewExecutionContext(wf *Workflow) *ExecutionContext {
	return &ExecutionContext{
		Workflow:    wf,
		NodeOutputs: make(map[string][]Item),
		Variables:   make(map[string]interface{}),
	}
}

// SetNodeOutput lưu kết quả dữ liệu ra của 1 node
func (c *ExecutionContext) SetNodeOutput(nodeID string, items []Item) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.NodeOutputs[nodeID] = items
}

// GetNodeOutput lấy kết quả của node trước đó
func (c *ExecutionContext) GetNodeOutput(nodeID string) []Item {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.NodeOutputs[nodeID]
}
