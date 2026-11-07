package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes"
	"github.com/tiendc/go-deepcopy"
)

type CredentialResolver interface {
	GetCredential(id string) (*model.Credential, error)
}

type Engine struct {
	registry     *nodes.Registry
	credResolver CredentialResolver
}

// RunOptions selects the graph and data for an execution.
type RunOptions struct {
	NodeID       string
	InputData    []model.Item
	PreviousOnly bool
	TriggerID    string
	TriggerData  []model.Item
	Manual       bool
	OnNode       func(model.NodeExecutionResult)
	SeedOutputs  map[string][][]model.Item
	InputSources []model.InputSource
}

type inputLink struct {
	source string
	output int
	target model.ConnectionTarget
}

type executionGraph struct {
	nodes    map[string]model.Node
	parents  map[string][]inputLink
	children map[string][]string
	order    []string
}

func NewEngine(registry *nodes.Registry) *Engine                    { return &Engine{registry: registry} }
func (e *Engine) SetCredentialResolver(resolver CredentialResolver) { e.credResolver = resolver }

func (e *Engine) Execute(ctx context.Context, wf *model.Workflow) (*model.ExecutionResult, error) {
	return e.Run(ctx, wf, RunOptions{Manual: true})
}

// ExecuteWithTrigger keeps the existing entry point for callers without a trigger ID.
func (e *Engine) ExecuteWithTrigger(ctx context.Context, wf *model.Workflow, data []model.Item) (*model.ExecutionResult, error) {
	return e.Run(ctx, wf, RunOptions{TriggerData: data})
}

func (e *Engine) graph(wf *model.Workflow) (*executionGraph, error) {
	if wf == nil {
		return nil, fmt.Errorf("Workflow is required")
	}
	g := &executionGraph{nodes: map[string]model.Node{}, parents: map[string][]inputLink{}, children: map[string][]string{}}
	for _, n := range wf.Nodes {
		if n.ID == "" {
			return nil, fmt.Errorf("A node ID is missing")
		}
		if _, exists := g.nodes[n.ID]; exists {
			return nil, fmt.Errorf("Node ID %q is repeated", n.ID)
		}
		if _, err := e.registry.Get(n.Type); err != nil {
			return nil, err
		}
		g.nodes[n.ID] = n
		g.order = append(g.order, n.ID)
	}
	for _, source := range g.order {
		types := make([]string, 0, len(wf.Connections[source]))
		for kind := range wf.Connections[source] {
			types = append(types, kind)
		}
		sort.Strings(types)
		for _, kind := range types {
			for output, targets := range wf.Connections[source][kind] {
				for _, target := range targets {
					if _, exists := g.nodes[target.Node]; !exists || target.Index < 0 {
						return nil, fmt.Errorf("Connection from %q has an invalid target", source)
					}
					g.parents[target.Node] = append(g.parents[target.Node], inputLink{source: source, output: output, target: target})
					g.children[source] = append(g.children[source], target.Node)
				}
			}
		}
	}
	for source := range wf.Connections {
		if _, exists := g.nodes[source]; !exists {
			return nil, fmt.Errorf("Connection source %q does not exist", source)
		}
	}
	// Validate the complete graph before any handler can perform an action.
	pending := map[string]int{}
	queue := []string{}
	for _, id := range g.order {
		pending[id] = len(g.parents[id])
		if pending[id] == 0 {
			queue = append(queue, id)
		}
	}
	seen := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		seen++
		for _, child := range g.children[id] {
			pending[child]--
			if pending[child] == 0 {
				queue = append(queue, child)
			}
		}
	}
	if seen != len(g.order) {
		return nil, fmt.Errorf("This workflow contains a cycle. Remove the repeated connection before running it")
	}
	return g, nil
}

func (e *Engine) Run(ctx context.Context, wf *model.Workflow, options RunOptions) (*model.ExecutionResult, error) {
	result := &model.ExecutionResult{ExecutionID: fmt.Sprintf("exec_%d", time.Now().UnixNano()), Status: "running", StartedAt: time.Now(), NodeResults: map[string]model.NodeExecutionResult{}}
	if wf != nil {
		result.WorkflowID = wf.ID
	}
	defer func() { result.FinishedAt = time.Now() }()
	fail := func(err error) (*model.ExecutionResult, error) {
		result.Status = "error"
		result.Error = err.Error()
		return result, err
	}
	g, err := e.graph(wf)
	if err != nil {
		return fail(err)
	}
	execCtx := model.NewExecutionContext(wf)
	execCtx.TriggerData = options.TriggerData
	for id, output := range options.SeedOutputs {
		if _, exists := g.nodes[id]; !exists {
			return fail(fmt.Errorf("Cached output refers to a missing node"))
		}
		execCtx.SetNodeOutput(id, output)
	}
	if options.NodeID != "" && !options.PreviousOnly {
		current, exists := g.nodes[options.NodeID]
		if !exists {
			return fail(fmt.Errorf("The selected node does not exist"))
		}
		res := e.executeNode(ctx, execCtx, current, options.InputData, options.InputSources, options)
		result.NodeResults[current.ID] = res
		result.Status = res.Status
		if res.Status == "skipped" {
			result.Status = "success"
		}
		result.Error = res.Error
		return result, nil
	}
	included := map[string]bool{}
	roots := map[string]bool{}
	var visitChildren func(string)
	visitChildren = func(id string) {
		if included[id] {
			return
		}
		included[id] = true
		for _, child := range g.children[id] {
			visitChildren(child)
		}
	}
	if options.NodeID != "" {
		if _, exists := g.nodes[options.NodeID]; !exists {
			return fail(fmt.Errorf("The selected node does not exist"))
		}
		var visitParents func(string)
		visitParents = func(id string) {
			for _, link := range g.parents[id] {
				if !included[link.source] {
					included[link.source] = true
					visitParents(link.source)
				}
			}
		}
		visitParents(options.NodeID)
	} else if options.TriggerID != "" {
		n, exists := g.nodes[options.TriggerID]
		if !exists {
			return fail(fmt.Errorf("The trigger does not exist"))
		}
		handler, _ := e.registry.Get(n.Type)
		if handler.Descriptor().Category != "trigger" {
			return fail(fmt.Errorf("The selected node is not a trigger"))
		}
		roots[n.ID] = true
		visitChildren(n.ID)
	} else {
		hasManual := false
		for _, id := range g.order {
			if g.nodes[id].Type == "deskmation.manualTrigger" && !g.nodes[id].Disabled {
				hasManual = true
			}
		}
		for _, id := range g.order {
			if len(g.parents[id]) == 0 && (!options.Manual || !hasManual || g.nodes[id].Type == "deskmation.manualTrigger") {
				roots[id] = true
				visitChildren(id)
			}
		}
	}
	pending := map[string]int{}
	queue := []string{}
	for _, id := range g.order {
		if !included[id] {
			continue
		}
		for _, link := range g.parents[id] {
			if included[link.source] {
				pending[id]++
			}
		}
		if pending[id] == 0 {
			queue = append(queue, id)
			if options.NodeID != "" {
				roots[id] = true
			}
		}
	}
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			result.Status = "cancelled"
			result.Error = err.Error()
			return result, err
		}
		id := queue[0]
		queue = queue[1:]
		input := []model.Item{}
		sources := []model.InputSource{}
		for _, link := range g.parents[id] {
			items := execCtx.GetNodeOutput(link.source, link.output)
			input = append(input, items...)
			if included[link.source] {
				sources = append(sources, model.InputSource{NodeID: link.source, OutputIndex: link.output, InputIndex: link.target.Index, Data: items})
			}
		}
		current := g.nodes[id]
		if roots[id] || len(input) > 0 {
			res := e.executeNode(ctx, execCtx, current, input, sources, options)
			result.NodeResults[id] = res
			execCtx.SetNodeOutput(id, res.Data)
			if res.Status == "cancelled" || (res.Status == "error" && current.OnError != "continue") {
				result.Status = res.Status
				result.Error = res.Error
				return result, nil
			}
		} else if options.OnNode != nil {
			options.OnNode(model.NodeExecutionResult{NodeID: id, Status: "skipped"})
		}
		for _, child := range g.children[id] {
			if included[child] {
				pending[child]--
				if pending[child] == 0 {
					queue = append(queue, child)
				}
			}
		}
	}
	if options.PreviousOnly {
		input := []model.Item{}
		sources := []model.InputSource{}
		for _, link := range g.parents[options.NodeID] {
			items := execCtx.GetNodeOutput(link.source, link.output)
			input = append(input, items...)
			sources = append(sources, model.InputSource{NodeID: link.source, OutputIndex: link.output, InputIndex: link.target.Index, Data: items})
		}
		result.NodeResults[options.NodeID] = model.NodeExecutionResult{NodeID: options.NodeID, NodeName: g.nodes[options.NodeID].Name, Status: "ready", InputData: input, InputSources: sources}
	}
	result.Status = "success"
	return result, nil
}

func (e *Engine) executeNode(ctx context.Context, execCtx *model.ExecutionContext, current model.Node, input []model.Item, sources []model.InputSource, options RunOptions) model.NodeExecutionResult {
	result := model.NodeExecutionResult{NodeID: current.ID, NodeName: current.Name, Status: "running", InputData: []model.Item{}, InputSources: sources}
	notify := func() {
		if options.OnNode != nil {
			options.OnNode(result)
		}
	}
	start := time.Now()
	descriptorHandler, _ := e.registry.Get(current.Type)
	result.OutputNames = descriptorHandler.Descriptor().Outputs
	if current.Type == "deskmation.switch" && current.TypeVersion >= 2 {
		result.OutputNames = []string{}
		rules, _ := current.Parameters["rules"].([]interface{})
		for i, raw := range rules {
			label := fmt.Sprintf("Output %d", i)
			if row, ok := raw.(map[string]interface{}); ok {
				if name, ok := row["label"].(string); ok && name != "" {
					label = name
				}
			}
			result.OutputNames = append(result.OutputNames, label)
		}
		result.OutputNames = append(result.OutputNames, "fallback")
	}

	err := deepcopy.Copy(&result.InputData, input)
	if err == nil {
		err = deepcopy.Copy(&result.InputSources, sources)
	}
	var executionInput []model.Item
	if err == nil {
		err = deepcopy.Copy(&executionInput, input)
	}
	input = executionInput
	if result.InputData == nil {
		result.InputData = []model.Item{}
	}
	if err != nil {
		result.Status = "error"
		result.Error = "Input data is not valid JSON"
		notify()
		return result
	}
	if current.ExecuteOnce && len(input) > 1 {
		input = input[:1]
	}
	if current.Disabled {
		result.Status = "skipped"
		handler, _ := e.registry.Get(current.Type)
		if handler.Descriptor().Category != "trigger" {
			result.Data = [][]model.Item{input}
		}
		notify()
		return result
	}
	if options.Manual {
		if pinned, exists := execCtx.Workflow.PinData[current.ID]; exists {
			result.Status = "success"
			result.Data = pinned
			result.Pinned = true
			notify()
			return result
		}
	}
	for _, credID := range current.Credentials {
		if credID == "" {
			continue
		}
		if e.credResolver == nil {
			err = fmt.Errorf("The credential service is unavailable")
			break
		}
		cred, credErr := e.credResolver.GetCredential(credID)
		if credErr != nil || cred == nil {
			err = fmt.Errorf("Credential %q could not be loaded. Select a valid credential", credID)
			break
		}
		execCtx.SetCredential(credID, cred.Data)
	}
	if err == nil {
		handler, lookupErr := e.registry.Get(current.Type)
		err = lookupErr
		if err == nil {
			current.Parameters, err = node.PrepareParameters(handler.Descriptor().Properties, current.Parameters, len(current.Credentials) > 0)
		}
		if err == nil {
			notify()
			if current.Type == "deskmation.wait" {
				result.Status = "waiting"
				notify()
			}
			attempts := 1
			if current.RetryOnFail {
				attempts = current.MaxTries
				if attempts < 1 {
					attempts = 3
				}
				if attempts > 10 {
					attempts = 10
				}
			}
			for attempt := 0; attempt < attempts; attempt++ {
				if cancellation := ctx.Err(); cancellation != nil {
					err = cancellation
					break
				}
				result.Data, err = handler.Execute(ctx, execCtx, &current, input)
				if err == nil || ctx.Err() != nil {
					break
				}
				if attempt+1 < attempts {
					delay := current.WaitBetweenTries
					if delay < 0 {
						delay = 0
					}
					if delay > 60000 {
						delay = 60000
					}
					select {
					case <-time.After(time.Duration(delay) * time.Millisecond):
					case <-ctx.Done():
						err = ctx.Err()
					}
				}
			}
		}
	}
	if err == nil {
		if _, outputErr := json.Marshal(result.Data); outputErr != nil {
			err = fmt.Errorf("Output data is not valid JSON: %w", outputErr)
			result.Data = nil
		}
	}
	result.ExecutionTime = time.Since(start)
	result.Logs = execCtx.GetNodeLogs(current.ID)
	result.Status = "success"
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
		var structured *model.NodeErrorData
		if errors.As(err, &structured) {
			result.ErrorData = structured.Data
		}
		if ctx.Err() != nil {
			result.Status = "cancelled"
		}
		if current.OnError == "continue" && result.Status == "error" {
			result.Data = [][]model.Item{{{JSON: map[string]interface{}{"error": result.Error}}}}
		}
	}
	notify()
	return result
}
