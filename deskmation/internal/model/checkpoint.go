package model

import "time"

type ExecutionCheckpoint struct {
	Completed          map[string]map[string]bool `json:"completed"`
	Loops              map[string]*LoopCheckpoint `json:"loops"`
	Outputs            map[string][][]Item        `json:"outputs"`
	Wait               *WaitCheckpoint            `json:"wait"`
	PreviousWaitResult *NodeExecutionResult       `json:"previousWaitResult,omitempty"`
	NodeID             string                     `json:"nodeId,omitempty"`
	PreviousOnly       bool                       `json:"previousOnly,omitempty"`
	InputData          []Item                     `json:"inputData,omitempty"`
	InputSources       []InputSource              `json:"inputSources,omitempty"`
}

type LoopCheckpoint struct {
	Position  int                 `json:"position"`
	Dynamic   bool                `json:"dynamic,omitempty"`
	Record    NodeExecutionResult `json:"record"`
	Input     []Item              `json:"input"`
	Output    []Item              `json:"output"`
	Iteration int                 `json:"iteration"`
	BatchSize int                 `json:"batchSize"`
	Count     int                 `json:"count"`
	Started   bool                `json:"started"`
}

type WaitCheckpoint struct {
	NodeID           string      `json:"nodeId"`
	Scope            string      `json:"scope"`
	Mode             string      `json:"mode"`
	Until            time.Time   `json:"until,omitempty"`
	Token            string      `json:"token,omitempty"`
	ResumeURL        string      `json:"resumeUrl,omitempty"`
	ChildExecutionID string      `json:"childExecutionId,omitempty"`
	FormTitle        string      `json:"formTitle,omitempty"`
	FormFields       []FormField `json:"formFields,omitempty"`
}

type FormField struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

type ChildWaitingError struct{ ExecutionID string }

func (e *ChildWaitingError) Error() string { return "The child workflow is waiting" }

type ExecutionState struct {
	ExecutionID string          `json:"executionId"`
	Status      string          `json:"status"`
	Wait        *WaitCheckpoint `json:"wait,omitempty"`
}
