package model

import (
	"os"
	"path/filepath"
	"time"
	_ "time/tzdata"
)

// BinaryData chứa thông tin metadata và đường dẫn tệp tin nhị phân trên ổ đĩa
type BinaryData struct {
	FileName  string `json:"fileName"`
	MimeType  string `json:"mimeType"`
	FilePath  string `json:"filePath"`
	FileSize  int64  `json:"fileSize"`
	Temporary bool   `json:"temporary,omitempty"`
}

func GetBinaryTempDir() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	dir := filepath.Join(configDir, "Deskmation", "temp")
	_ = os.MkdirAll(dir, 0700)
	return dir
}

// Item đại diện cho 1 phần tử dữ liệu trong luồng thực thi (tương tự như { json, binary } trong n8n)
type Item struct {
	JSON       map[string]interface{} `json:"json"`
	Binary     map[string]BinaryData  `json:"binary,omitempty"`
	PairedItem []ItemLink             `json:"pairedItem,omitempty"`
}

type ItemLink struct {
	NodeID      string `json:"nodeId"`
	OutputIndex int    `json:"outputIndex"`
	ItemIndex   int    `json:"itemIndex"`
	RunIndex    int    `json:"runIndex"`
}

type IMAPCursor struct {
	Identity    string `json:"identity"`
	UIDValidity uint32 `json:"uidValidity"`
	UID         uint32 `json:"uid"`
}

// Position tọa độ node trên React Flow canvas [X, Y]
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Node đại diện cho một node trong workflow
type Node struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Type             string                 `json:"type"`        // e.g. "deskmation.manualTrigger", "deskmation.httpRequest"
	TypeVersion      int                    `json:"typeVersion"` // e.g. 1
	Position         Position               `json:"position"`
	Parameters       map[string]interface{} `json:"parameters"`
	Credentials      map[string]string      `json:"credentials,omitempty"` // map[credentialType] -> credentialID
	Disabled         bool                   `json:"disabled,omitempty"`
	ExecuteOnce      bool                   `json:"executeOnce,omitempty"`
	RetryOnFail      bool                   `json:"retryOnFail,omitempty"`
	MaxTries         int                    `json:"maxTries,omitempty"`
	WaitBetweenTries int                    `json:"waitBetweenTries,omitempty"`
	OnError          string                 `json:"onError,omitempty"`
}

// ConnectionTarget đích đến của kết nối
type ConnectionTarget struct {
	Node  string `json:"node"`  // Node ID đích
	Type  string `json:"type"`  // e.g. "main"
	Index int    `json:"index"` // Output index (thường là 0)
}

// Connections đại diện cho đồ thị liên kết giữa các node (SourceNodeID -> OutputType -> TargetList)
type Connections map[string]map[string][][]ConnectionTarget

// Workflow cấu trúc dữ liệu workflow hoàn chỉnh
type Workflow struct {
	VersionID          string                 `json:"versionId,omitempty"`
	PublishedVersionID string                 `json:"publishedVersionId,omitempty"`
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	Active             bool                   `json:"active"`
	Nodes              []Node                 `json:"nodes"`
	Connections        Connections            `json:"connections"`
	Settings           map[string]interface{} `json:"settings,omitempty"`
	PinData            map[string][][]Item    `json:"pinData,omitempty"`
	CreatedAt          time.Time              `json:"createdAt"`
	UpdatedAt          time.Time              `json:"updatedAt"`
}

type WorkflowVersion struct {
	VersionID  string    `json:"versionId"`
	WorkflowID string    `json:"workflowId"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"createdAt"`
	Published  bool      `json:"published"`
}

// NodeExecutionResult kết quả chạy của 1 node cụ thể
type NodeExecutionResult struct {
	RunCount       int                    `json:"runCount,omitempty"`
	SubExecutionID string                 `json:"subExecutionId,omitempty"`
	NodeID         string                 `json:"nodeId"`
	NodeName       string                 `json:"nodeName"`
	Status         string                 `json:"status"` // "success", "error", "skipped"
	ExecutionTime  time.Duration          `json:"executionTime"`
	Data           [][]Item               `json:"data"` // Mảng 2 chiều theo từng output port
	ErrorData      map[string]interface{} `json:"errorData,omitempty"`
	Logs           []string               `json:"logs,omitempty"`
	Error          string                 `json:"error,omitempty"`
	OutputNames    []string               `json:"outputNames,omitempty"`
	InputData      []Item                 `json:"inputData"`
	InputSources   []InputSource          `json:"inputSources,omitempty"`
	Pinned         bool                   `json:"pinned,omitempty"`
	WaitingUntil   string                 `json:"waitingUntil,omitempty"`
}

type InputSource struct {
	NodeID      string `json:"nodeId"`
	OutputIndex int    `json:"outputIndex"`
	InputIndex  int    `json:"inputIndex"`
	Data        []Item `json:"data"`
}

type NodeExecutionRequest struct {
	Workflow          *Workflow           `json:"workflow"`
	NodeID            string              `json:"nodeId"`
	InputData         []Item              `json:"inputData"`
	RunPrevious       bool                `json:"runPrevious"`
	RequestID         string              `json:"requestId"`
	SourceExecutionID string              `json:"sourceExecutionId,omitempty"`
	PreviousOutputs   map[string][][]Item `json:"previousOutputs,omitempty"`
	InputSources      []InputSource       `json:"inputSources,omitempty"`
}

// ExecutionResult kết quả toàn bộ lượt chạy workflow
type ExecutionResult struct {
	StaticData        map[string]interface{}         `json:"staticData,omitempty"`
	StaticVersion     int64                          `json:"staticVersion,omitempty"`
	NodeID            string                         `json:"nodeId,omitempty"`
	PreviousOnly      bool                           `json:"previousOnly,omitempty"`
	TriggerCursor     *IMAPCursor                    `json:"triggerCursor,omitempty"`
	Checkpoint        *ExecutionCheckpoint           `json:"checkpoint,omitempty"`
	CallStack         []string                       `json:"callStack,omitempty"`
	OutputData        []Item                         `json:"-"`
	ParentExecutionID string                         `json:"parentExecutionId,omitempty"`
	ExecutionID       string                         `json:"executionId"`
	WorkflowID        string                         `json:"workflowId"`
	Status            string                         `json:"status"` // "running", "success", "error"
	StartedAt         time.Time                      `json:"startedAt"`
	FinishedAt        time.Time                      `json:"finishedAt"`
	NodeResults       map[string]NodeExecutionResult `json:"nodeResults"`
	Error             string                         `json:"error,omitempty"`
	Workflow          *Workflow                      `json:"workflow,omitempty"`
	TriggerID         string                         `json:"triggerId,omitempty"`
	TriggerData       []Item                         `json:"triggerData,omitempty"`
	Manual            bool                           `json:"manual,omitempty"`
	RetryOf           string                         `json:"retryOf,omitempty"`
	RunOutputs        map[string][][][]Item          `json:"runOutputs,omitempty"`
}

// ExecutionSummary tóm tắt 1 lượt thực thi cho Dashboard
type ExecutionSummary struct {
	ExecutionID  string    `json:"executionId"`
	WorkflowID   string    `json:"workflowId"`
	WorkflowName string    `json:"workflowName,omitempty"`
	Status       string    `json:"status"`
	StartedAt    time.Time `json:"startedAt"`
	FinishedAt   time.Time `json:"finishedAt"`
	DurationMs   int64     `json:"durationMs"`
	Error        string    `json:"error,omitempty"`
}

// NodeErrorData retains structured error fields for the editor.
type NodeErrorData struct {
	Message string
	Data    map[string]interface{}
}

func (err *NodeErrorData) Error() string { return err.Message }
