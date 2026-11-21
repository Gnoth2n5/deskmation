package core

import (
	"context"
	"crypto/rand"
	"deskmation/internal/model"
	"deskmation/internal/nodes/wait"
	"encoding/base64"
	"fmt"
	"time"
)

func newResumeToken() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func prepareWait(ctx context.Context, execution *model.ExecutionContext, current model.Node, input []model.Item, options RunOptions) (*model.WaitCheckpoint, error) {
	mode, _ := current.Parameters["mode"].(string)
	if mode == "" {
		mode = "interval"
	}
	state := &model.WaitCheckpoint{NodeID: current.ID, Scope: options.Scope, Mode: mode, Token: options.ResumeToken, ResumeURL: execution.ResumeURL}
	switch mode {
	case "interval", "until":
		duration, err := wait.Duration(context.WithoutCancel(ctx), execution, &current, input)
		if err != nil {
			return nil, err
		}
		if duration <= 0 {
			return nil, nil
		}
		state.Until = time.Now().Add(duration).UTC()
	case "webhook":
	case "form":
		fields, err := wait.FormFields(current.Parameters)
		if err != nil {
			return nil, err
		}
		state.FormFields = fields
		state.FormTitle, _ = current.Parameters["formTitle"].(string)
	default:
		return nil, fmt.Errorf("Select a supported Wait mode")
	}
	return state, nil
}

func storeWaitingResult(result *model.ExecutionResult, record model.NodeExecutionResult, options RunOptions) {
	result.Status = "waiting"
	if options.State.Wait != nil && options.State.Wait.NodeID == record.NodeID {
		if previous, ok := result.NodeResults[record.NodeID]; ok {
			options.State.PreviousWaitResult = &previous
		}
		result.NodeResults[record.NodeID] = record
	}
}

func resumeNode(record model.NodeExecutionResult, input []model.Item, options RunOptions) model.NodeExecutionResult {
	record.Status = "success"
	record.WaitingUntil = ""
	record.Data = [][]model.Item{input}
	if options.ResumeWait.Mode == "child" {
		child := options.ResumeChild
		if child == nil {
			record.Status = "error"
			record.Error = "The child execution is unavailable"
		} else if child.Status != "success" {
			record.Status = "error"
			record.Error = "The child workflow failed: " + child.Error
			record.SubExecutionID = child.ExecutionID
		} else {
			record.Data = [][]model.Item{child.OutputData}
			record.SubExecutionID = child.ExecutionID
		}
	} else if options.ResumeWait.Mode == "webhook" || options.ResumeWait.Mode == "form" {
		out := make([]model.Item, len(options.ResumeData))
		copy(out, options.ResumeData)
		links := model.PairAll(input)
		for i := range out {
			out[i].PairedItem = links
		}
		record.Data = [][]model.Item{out}
	}
	return record
}
