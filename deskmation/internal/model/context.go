package model

import (
	"sync"
)

// ExecutionContext lưu trữ trạng thái chạy và dữ liệu đầu ra của các node theo từng cổng ra
type ExecutionContext struct {
	mu          sync.RWMutex
	Workflow    *Workflow
	NodeOutputs map[string][][]Item // map[NodeID][outputIndex] -> []Item
	Variables   map[string]interface{}
}

// NewExecutionContext khởi tạo context mới cho lượt chạy
func NewExecutionContext(wf *Workflow) *ExecutionContext {
	return &ExecutionContext{
		Workflow:    wf,
		NodeOutputs: make(map[string][][]Item),
		Variables:   make(map[string]interface{}),
	}
}

// SetNodeOutput lưu kết quả dữ liệu ra của 1 node (mảng 2 chiều theo từng output port)
func (c *ExecutionContext) SetNodeOutput(nodeID string, outputs [][]Item) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.NodeOutputs[nodeID] = outputs
}

// GetNodeOutput lấy kết quả tại một cổng ra cụ thể của node
func (c *ExecutionContext) GetNodeOutput(nodeID string, outputIndex int) []Item {
	c.mu.RLock()
	defer c.mu.RUnlock()
	outputs, ok := c.NodeOutputs[nodeID]
	if !ok || outputIndex < 0 || outputIndex >= len(outputs) {
		return nil
	}
	return outputs[outputIndex]
}
