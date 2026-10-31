package core

import (
	"context"
	"fmt"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

// Engine bộ máy thực thi workflow theo mô hình đồ thị DAG đa cổng ra
type Engine struct {
	registry *nodes.Registry
}

func NewEngine(registry *nodes.Registry) *Engine {
	return &Engine{
		registry: registry,
	}
}

// Execute chạy một workflow hoàn chỉnh với khả năng định tuyến đa cổng ra
func (e *Engine) Execute(ctx context.Context, wf *model.Workflow) (*model.ExecutionResult, error) {
	startTime := time.Now()
	result := &model.ExecutionResult{
		ExecutionID: fmt.Sprintf("exec_%d", time.Now().UnixNano()),
		WorkflowID:  wf.ID,
		Status:      "running",
		StartedAt:   startTime,
		NodeResults: make(map[string]model.NodeExecutionResult),
	}

	execCtx := model.NewExecutionContext(wf)

	// 1. Tạo bản đồ tra cứu node theo ID
	nodeMap := make(map[string]model.Node)
	for _, n := range wf.Nodes {
		nodeMap[n.ID] = n
	}

	// 2. Tìm các kết nối đến (Inbound connections) để xác định node bắt đầu
	inboundCount := make(map[string]int)
	for _, targetsByType := range wf.Connections {
		for _, targetLists := range targetsByType {
			for _, targets := range targetLists {
				for _, t := range targets {
					inboundCount[t.Node]++
				}
			}
		}
	}

	// 3. Hàng đợi thực thi (Queue) - bắt đầu từ các node không có kết nối đến (hoặc trigger)
	var queue []string
	for _, n := range wf.Nodes {
		if inboundCount[n.ID] == 0 {
			queue = append(queue, n.ID)
		}
	}

	// Nếu không có node nào hoặc có chu trình, fallback lấy node đầu tiên
	if len(queue) == 0 && len(wf.Nodes) > 0 {
		queue = append(queue, wf.Nodes[0].ID)
	}

	visited := make(map[string]bool)

	// 4. Vòng lặp duyệt đồ thị
	for len(queue) > 0 {
		currNodeID := queue[0]
		queue = queue[1:]

		if visited[currNodeID] {
			continue
		}
		visited[currNodeID] = true

		currNode, exists := nodeMap[currNodeID]
		if !exists || currNode.Disabled {
			continue
		}

		handler, err := e.registry.Get(currNode.Type)
		if err != nil {
			result.Status = "error"
			result.Error = fmt.Sprintf("Node '%s' (%s) lỗi: %v", currNode.Name, currNode.Type, err)
			break
		}

		// Lấy dữ liệu từ đúng cổng ra của các node cha nối tới currNodeID
		var inputData []model.Item
		for srcID, targetsByType := range wf.Connections {
			for _, targetLists := range targetsByType {
				for outputIdx, targets := range targetLists {
					for _, t := range targets {
						if t.Node == currNodeID {
							prevOutput := execCtx.GetNodeOutput(srcID, outputIdx)
							inputData = append(inputData, prevOutput...)
						}
					}
				}
			}
		}

		nodeStart := time.Now()
		outputData, err := handler.Execute(ctx, execCtx, &currNode, inputData)
		nodeDuration := time.Since(nodeStart)

		if err != nil {
			result.NodeResults[currNodeID] = model.NodeExecutionResult{
				NodeID:        currNodeID,
				NodeName:      currNode.Name,
				Status:        "error",
				ExecutionTime: nodeDuration,
				Error:         err.Error(),
			}
			result.Status = "error"
			result.Error = fmt.Sprintf("Node '%s' thực thi lỗi: %v", currNode.Name, err)
			break
		}

		// Lưu kết quả ra mảng 2 chiều theo từng output port
		execCtx.SetNodeOutput(currNodeID, outputData)
		result.NodeResults[currNodeID] = model.NodeExecutionResult{
			NodeID:        currNodeID,
			NodeName:      currNode.Name,
			Status:        "success",
			ExecutionTime: nodeDuration,
			Data:          outputData,
		}

		// Kích hoạt các node tiếp theo DỰA TRÊN CỔNG RA CÓ DỮ LIỆU
		if typeConnections, ok := wf.Connections[currNodeID]; ok {
			for _, targetLists := range typeConnections {
				for outputIdx, targets := range targetLists {
					// Chỉ kích hoạt nhánh này nếu cổng ra đó có dữ liệu (theo chuẩn n8n)
					if outputIdx < len(outputData) && len(outputData[outputIdx]) > 0 {
						for _, t := range targets {
							if !visited[t.Node] {
								queue = append(queue, t.Node)
							}
						}
					}
				}
			}
		}
	}

	result.FinishedAt = time.Now()
	if result.Status == "running" {
		result.Status = "success"
	}

	return result, nil
}
