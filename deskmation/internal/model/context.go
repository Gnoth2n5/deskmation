package model

import (
	"context"
	"slices"
	"sync"
)

// ExecutionContext lưu trữ trạng thái chạy và dữ liệu đầu ra của các node theo từng cổng ra
type ExecutionContext struct {
	mu          sync.RWMutex
	Context     context.Context
	Workflow    *Workflow
	NodeOutputs map[string][][]Item               // map[NodeID][outputIndex] -> []Item
	Credentials map[string]map[string]interface{} // map[credentialID] -> decrypted credentials data
	NodeLogs    map[string][]string               // map[NodeID] -> logs (e.g. from console.log)
	TriggerData []Item                            // Dữ liệu kích hoạt ban đầu từ Webhook hoặc Cron
}

// NewExecutionContext khởi tạo context mới cho lượt chạy
func NewExecutionContext(wf *Workflow) *ExecutionContext {
	return &ExecutionContext{
		Context:     context.Background(),
		Workflow:    wf,
		NodeOutputs: make(map[string][][]Item),
		Credentials: make(map[string]map[string]interface{}),
		NodeLogs:    make(map[string][]string),
	}
}

// SetCredential lưu dữ liệu credential đã giải mã vào context
func (c *ExecutionContext) SetCredential(id string, data map[string]interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Credentials[id] = data
}

// GetCredential lấy dữ liệu credential theo ID
func (c *ExecutionContext) GetCredential(id string) map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Credentials[id]
}

// AppendNodeLog ghi thêm log cho một node
func (c *ExecutionContext) AppendNodeLog(nodeID string, msg string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.NodeLogs[nodeID] = append(c.NodeLogs[nodeID], msg)
}

// GetNodeLogs lấy toàn bộ log của một node
func (c *ExecutionContext) GetNodeLogs(nodeID string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.NodeLogs[nodeID])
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
