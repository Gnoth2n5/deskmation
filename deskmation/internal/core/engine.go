package core

import (
	"context"
	"fmt"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

// CredentialResolver interface trừu tượng để Engine lấy dữ liệu credentials đã giải mã
type CredentialResolver interface {
	GetCredential(id string) (*model.Credential, error)
}

// Engine bộ máy thực thi workflow theo mô hình đồ thị DAG đa cổng ra với bảo vệ chống lặp và timeout
type Engine struct {
	registry     *nodes.Registry
	credResolver CredentialResolver
}

func NewEngine(registry *nodes.Registry) *Engine {
	return &Engine{
		registry: registry,
	}
}

// SetCredentialResolver thiết lập bộ phân giải credentials
func (e *Engine) SetCredentialResolver(resolver CredentialResolver) {
	e.credResolver = resolver
}

// Execute chạy một workflow hoàn chỉnh với khả năng định tuyến đa cổng ra
func (e *Engine) Execute(ctx context.Context, wf *model.Workflow) (*model.ExecutionResult, error) {
	return e.ExecuteWithTrigger(ctx, wf, nil)
}

// ExecuteWithTrigger chạy workflow với dữ liệu khởi đầu từ trigger (Webhook/Cron)
func (e *Engine) ExecuteWithTrigger(ctx context.Context, wf *model.Workflow, triggerData []model.Item) (*model.ExecutionResult, error) {
	startTime := time.Now()
	result := &model.ExecutionResult{
		ExecutionID: fmt.Sprintf("exec_%d", time.Now().UnixNano()),
		WorkflowID:  wf.ID,
		Status:      "running",
		StartedAt:   startTime,
		NodeResults: make(map[string]model.NodeExecutionResult),
	}

	execCtx := model.NewExecutionContext(wf)
	execCtx.TriggerData = triggerData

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
	stepCount := 0
	const maxSteps = 500 // Giới hạn số bước thực thi tối đa để chống vòng lặp vô tận (Loop Protection)

	// 4. Vòng lặp duyệt đồ thị
	for len(queue) > 0 {
		// Kiểm tra context cancellation / timeout
		select {
		case <-ctx.Done():
			result.Status = "cancelled"
			result.Error = "Workflow đã dừng do người dùng hủy hoặc hết thời gian chờ (timeout)"
			result.FinishedAt = time.Now()
			return result, ctx.Err()
		default:
		}

		stepCount++
		if stepCount > maxSteps {
			result.Status = "error"
			result.Error = fmt.Sprintf("Phát hiện nguy cơ lặp vô tận: workflow đã vượt quá giới hạn %d bước thực thi", maxSteps)
			break
		}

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

		// Nạp credentials nếu node yêu cầu
		if len(currNode.Credentials) > 0 && e.credResolver != nil {
			for _, credID := range currNode.Credentials {
				if credID != "" && execCtx.GetCredential(credID) == nil {
					if cred, err := e.credResolver.GetCredential(credID); err == nil && cred != nil && cred.Data != nil {
						execCtx.SetCredential(credID, cred.Data)
					}
				}
			}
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
		nodeLogs := execCtx.GetNodeLogs(currNodeID)

		if err != nil {
			result.NodeResults[currNodeID] = model.NodeExecutionResult{
				NodeID:        currNodeID,
				NodeName:      currNode.Name,
				Status:        "error",
				ExecutionTime: nodeDuration,
				Error:         err.Error(),
				Logs:          nodeLogs,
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
			Logs:          nodeLogs,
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
