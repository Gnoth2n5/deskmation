package core

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes"
	"deskmation/internal/nodes/merge"
	"deskmation/internal/nodes/wait"
	"github.com/tiendc/go-deepcopy"
)

type CredentialResolver interface {
	GetCredential(id string) (*model.Credential, error)
}

type WorkflowRunner interface {
	RunChild(context.Context, string, []model.Item, bool, string) (*model.ExecutionResult, error)
}

type Engine struct {
	registry       *nodes.Registry
	credResolver   CredentialResolver
	workflowRunner WorkflowRunner
}

// RunOptions selects the graph and data for an execution.
type RunOptions struct {
	Respond           func(model.WebhookReply) error
	StaticData        map[string]interface{}
	StaticVersion     int64
	TriggerCursor     *model.IMAPCursor
	NodeID            string
	InputData         []model.Item
	PreviousOnly      bool
	TriggerID         string
	TriggerData       []model.Item
	Manual            bool
	OnNode            func(model.NodeExecutionResult)
	SeedOutputs       map[string][][]model.Item
	SeedRuns          map[string][][][]model.Item
	RetryOf           string
	InputSources      []model.InputSource
	ParentExecutionID string
	Durable           bool
	Resume            *model.ExecutionResult
	ResumeData        []model.Item
	ResumeChild       *model.ExecutionResult
	ResumeBaseURL     string
	State             *model.ExecutionCheckpoint
	Scope             string
	ResumeWait        *model.WaitCheckpoint
	ResumeToken       string
	OnStart           func(*model.ExecutionResult) error
}

type inputLink struct {
	source string
	output int
	target model.ConnectionTarget
}

type executionGraph struct {
	nodes       map[string]model.Node
	parents     map[string][]inputLink
	children    map[string][]string
	order       []string
	topology    []string
	loopBodies  map[string]map[string]bool
	loopReturns map[string][]inputLink
}

func NewEngine(registry *nodes.Registry) *Engine                    { return &Engine{registry: registry} }
func (e *Engine) SetCredentialResolver(resolver CredentialResolver) { e.credResolver = resolver }
func (e *Engine) SetWorkflowRunner(runner WorkflowRunner)           { e.workflowRunner = runner }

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
		if n.Type == "deskmation.merge" {
			if _, err := merge.InputCount(&n); err != nil {
				return nil, err
			}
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
					if g.nodes[target.Node].Type == "deskmation.loop" && target.Index != 0 {
						return nil, fmt.Errorf("Loop Over Items has only input 0")
					}
					handler, _ := e.registry.Get(g.nodes[target.Node].Type)
					inputCount := len(handler.Descriptor().Inputs)
					if targetNode := g.nodes[target.Node]; targetNode.Type == "deskmation.merge" {
						inputCount, _ = merge.InputCount(&targetNode)
					}
					if inputCount > 0 && target.Index >= inputCount {
						return nil, fmt.Errorf("Connection input index is outside the node's inputs")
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
	if err := g.configureLoops(wf); err != nil {
		return nil, err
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
		g.topology = append(g.topology, id)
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

// ExecutionSignatures use parent results to track configuration changes in graph order.
func (e *Engine) ExecutionSignatures(wf *model.Workflow) (map[string]string, map[string]string, error) {
	g, err := e.graph(wf)
	if err != nil {
		return nil, nil, err
	}
	inputs, outputs := map[string]string{}, map[string]string{}
	hash := func(value interface{}) (string, error) {
		data, err := json.Marshal(value)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%x", sha256.Sum256(data)), nil
	}
	for _, id := range g.topology {
		parents := []interface{}{}
		for _, link := range g.parents[id] {
			parents = append(parents, []interface{}{link.source, link.output, link.target.Type, link.target.Index, outputs[link.source]})
		}
		inputs[id], err = hash([]interface{}{wf.ID, wf.Name, wf.Active, wf.Settings, parents})
		if err != nil {
			return nil, nil, err
		}
		current := g.nodes[id]
		current.Position = model.Position{}
		bodyConfiguration := []interface{}{}
		if body := g.loopBodies[id]; len(body) > 0 {
			for _, bodyID := range g.order {
				if !body[bodyID] {
					continue
				}
				bodyNode := g.nodes[bodyID]
				bodyNode.Position = model.Position{}
				bodyConfiguration = append(bodyConfiguration, []interface{}{bodyNode, wf.PinData[bodyID], wf.Connections[bodyID]})
			}
		}
		outputs[id], err = hash([]interface{}{inputs[id], current, wf.PinData[id], bodyConfiguration})
		if err != nil {
			return nil, nil, err
		}
	}
	return inputs, outputs, nil
}

func (e *Engine) Run(ctx context.Context, wf *model.Workflow, options RunOptions) (*model.ExecutionResult, error) {
	stack, _ := ctx.Value(workflowStackKey{}).([]string)
	if len(stack) == 0 {
		model.BinaryUse.RLock()
		defer model.BinaryUse.RUnlock()
	}
	result := &model.ExecutionResult{ExecutionID: fmt.Sprintf("exec_%d", time.Now().UnixNano()), Status: "running", StartedAt: time.Now(), NodeResults: map[string]model.NodeExecutionResult{}}
	if options.Resume != nil {
		if err := deepcopy.Copy(&result, options.Resume); err != nil {
			return nil, err
		}
		if result.Checkpoint == nil || result.Checkpoint.Wait == nil {
			return nil, fmt.Errorf("This execution has no waiting checkpoint")
		}
		options.Durable = true
		options.State = result.Checkpoint
		options.ResumeWait = options.State.Wait
		options.NodeID = options.State.NodeID
		options.PreviousOnly = options.State.PreviousOnly
		options.InputData = options.State.InputData
		options.InputSources = options.State.InputSources
		options.TriggerID = result.TriggerID
		options.TriggerData = result.TriggerData
		options.Manual = result.Manual
		options.ParentExecutionID = result.ParentExecutionID
		options.RetryOf = result.RetryOf
		if options.State.PreviousWaitResult != nil {
			result.NodeResults[options.ResumeWait.NodeID] = *options.State.PreviousWaitResult
		} else {
			delete(result.NodeResults, options.ResumeWait.NodeID)
		}
		options.State.PreviousWaitResult = nil
		options.State.Wait = nil
		result.Checkpoint = nil
		result.Status = "running"
		result.Error = ""
		result.OutputData = nil
		if len(result.CallStack) > 0 {
			ctx = context.WithValue(ctx, workflowStackKey{}, result.CallStack[:len(result.CallStack)-1])
		}
	}
	if options.Scope == "" {
		options.Scope = "root"
	}
	if options.Durable && options.State == nil {
		options.State = &model.ExecutionCheckpoint{Completed: map[string]map[string]bool{}, Loops: map[string]*model.LoopCheckpoint{}, NodeID: options.NodeID, PreviousOnly: options.PreviousOnly, InputData: options.InputData, InputSources: options.InputSources}
	}
	if wf != nil {
		result.WorkflowID = wf.ID
	}
	result.ParentExecutionID = options.ParentExecutionID
	result.NodeID, result.PreviousOnly = options.NodeID, options.PreviousOnly
	result.RetryOf = options.RetryOf
	if err := deepcopy.Copy(&result.Workflow, wf); err != nil {
		return nil, fmt.Errorf("Workflow data could not be copied: %w", err)
	}
	result.TriggerID, result.Manual = options.TriggerID, options.Manual
	if options.TriggerCursor != nil {
		cursor := *options.TriggerCursor
		result.TriggerCursor = &cursor
	}
	if err := deepcopy.Copy(&result.TriggerData, options.TriggerData); err != nil {
		return nil, err
	}
	defer func() {
		if result.Status == "waiting" {
			result.FinishedAt = time.Time{}
			result.Checkpoint = options.State
		} else {
			result.FinishedAt = time.Now()
		}
	}()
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
	execCtx.Context = ctx
	execCtx.Respond = options.Respond
	if e.credResolver != nil {
		execCtx.LoadCredential = e.credResolver.GetCredential
		if writer, ok := e.credResolver.(interface{ SaveCredential(*model.Credential) error }); ok {
			execCtx.SaveCredential = writer.SaveCredential
		}
	}
	if tables, ok := e.credResolver.(interface {
		RunDataTable(model.DataTableRequest) ([]model.DataRow, error)
	}); ok {
		execCtx.DataTable = tables.RunDataTable
	}
	execCtx.ExecutionID, execCtx.Manual = result.ExecutionID, options.Manual
	if options.Resume != nil {
		execCtx.StaticData = result.StaticData
	} else if options.StaticData != nil {
		execCtx.StaticData = options.StaticData
		result.StaticVersion = options.StaticVersion
	}
	if execCtx.StaticData == nil {
		execCtx.StaticData = map[string]interface{}{}
	}
	defer func() { result.StaticData = execCtx.StaticData }()
	if options.Durable {
		token, err := newResumeToken()
		if err != nil {
			return fail(err)
		}
		options.ResumeToken = token
		execCtx.ResumeURL = options.ResumeBaseURL + "/resume/" + token
		if options.Resume != nil {
			execCtx.NodeOutputs = options.State.Outputs
			execCtx.RunOutputs = result.RunOutputs
			if execCtx.RunOutputs == nil {
				execCtx.RunOutputs = map[string][][][]model.Item{}
			}
		}
	}
	defer func() {
		result.RunOutputs = execCtx.RunOutputs
		if options.State != nil {
			options.State.Outputs = execCtx.NodeOutputs
		}
	}()
	execCtx.TriggerData = options.TriggerData
	ctx, err = workflowContext(ctx, wf.ID)
	if err != nil {
		return fail(err)
	}
	execCtx.Context = ctx
	result.CallStack, _ = ctx.Value(workflowStackKey{}).([]string)
	execCtx.RunWorkflow = func(callCtx context.Context, id string, input []model.Item) (*model.ExecutionResult, error) {
		if e.workflowRunner == nil {
			return nil, fmt.Errorf("The workflow service is unavailable")
		}
		return e.workflowRunner.RunChild(callCtx, id, input, options.Manual, result.ExecutionID)
	}
	for id, output := range options.SeedOutputs {
		if _, exists := g.nodes[id]; !exists {
			return fail(fmt.Errorf("Cached output refers to a missing node"))
		}
		var snapshot [][]model.Item
		if err := deepcopy.Copy(&snapshot, output); err != nil {
			return fail(err)
		}
		execCtx.SetNodeOutput(id, snapshot)
	}
	for id, runs := range options.SeedRuns {
		if _, exists := options.SeedOutputs[id]; exists {
			var copied [][][]model.Item
			if err := deepcopy.Copy(&copied, runs); err != nil {
				return fail(err)
			}
			execCtx.RunOutputs[id] = copied
		}
	}
	if options.OnStart != nil {
		if err := options.OnStart(result); err != nil {
			return fail(fmt.Errorf("Execution history could not be started: %w", err))
		}
	}
	if options.NodeID != "" && !options.PreviousOnly {
		current, exists := g.nodes[options.NodeID]
		if !exists {
			return fail(fmt.Errorf("The selected node does not exist"))
		}
		for _, source := range options.InputSources {
			valid := false
			for _, link := range g.parents[current.ID] {
				valid = valid || (link.source == source.NodeID && link.output == source.OutputIndex && link.target.Index == source.InputIndex)
			}
			if !valid {
				return fail(fmt.Errorf("Input source does not match the selected node's connections"))
			}
		}
		res := e.executeNode(ctx, execCtx, current, options.InputData, options.InputSources, options)
		if res.Status == "waiting" {
			storeWaitingResult(result, res, options)
			return result, nil
		}
		execCtx.SetNodeOutput(current.ID, res.Data)
		result.NodeResults[current.ID] = res
		result.Status = res.Status
		if res.Status == "skipped" {
			result.Status = "success"
		}
		result.Error = res.Error
		for _, output := range res.Data {
			result.OutputData = append(result.OutputData, output...)
		}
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
		for _, body := range g.loopBodies {
			if body[options.NodeID] {
				return fail(fmt.Errorf("Run the workflow to load input for a loop body"))
			}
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
	active, err := e.runSubset(ctx, g, included, roots, execCtx, options, result, false)
	if err != nil {
		return result, err
	}
	if result.Status == "error" || result.Status == "cancelled" || result.Status == "waiting" {
		return result, nil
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
	for _, id := range g.order {
		if !active[id] {
			continue
		}
		terminal := true
		for _, child := range g.children[id] {
			if active[child] {
				terminal = false
			}
		}
		if terminal {
			for output := range result.NodeResults[id].Data {
				items := execCtx.GetNodeOutput(id, output)
				result.OutputData = append(result.OutputData, execCtx.LinkInputs(items, []model.InputSource{{NodeID: id, OutputIndex: output, Data: items}})...)
			}
		}
	}
	result.Status = "success"
	return result, nil
}

func (e *Engine) executeNode(ctx context.Context, execCtx *model.ExecutionContext, current model.Node, input []model.Item, sources []model.InputSource, options RunOptions) (result model.NodeExecutionResult) {
	execCtx.CurrentNodeID = current.ID
	input = execCtx.LinkInputs(input, sources)
	execCtx.ClearNodeLogs(current.ID)
	result = model.NodeExecutionResult{NodeID: current.ID, NodeName: current.Name, Status: "running", InputData: []model.Item{}, InputSources: sources}
	defer func() { finishErrorOutput(&result, current, input) }()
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
	grouped := map[int][]model.Item{}
	if len(sources) == 0 {
		grouped[0] = input
	} else {
		offset := 0
		for _, source := range sources {
			end := offset + len(source.Data)
			if end > len(input) {
				result.Status = "error"
				result.Error = "Input sources do not match the input items"
				notify()
				return result
			}
			grouped[source.InputIndex] = append(grouped[source.InputIndex], input[offset:end]...)
			offset = end
		}
		if offset != len(input) {
			result.Status = "error"
			result.Error = "Input sources do not match the input items"
			notify()
			return result
		}
	}
	execCtx.SetNodeInputs(current.ID, grouped)
	if len(descriptorHandler.Descriptor().Inputs) < 2 {
		grouped[0] = input
	}
	execCtx.SetSubExecutionID(current.ID, "")
	result.RunCount = 1
	if current.ExecuteOnce && len(input) > 1 {
		input = input[:1]
		for index, items := range grouped {
			if len(items) > 1 {
				grouped[index] = items[:1]
			}
		}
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
			if err := deepcopy.Copy(&result.Data, pinned); err != nil {
				result.Status = "error"
				result.Error = "Pinned data could not be copied"
				notify()
				return result
			}
			result.Pinned = true
			notify()
			return result
		}
	}
	hasCredential := false
	for credType, credID := range current.Credentials {
		if credID == "" {
			continue
		}
		if current.Type == "deskmation.mysql" || current.Type == "deskmation.postgres" || current.Type == "deskmation.sqlite" {
			if mode, _ := current.Parameters["connectionMode"].(string); mode != "" && mode != "credential" {
				continue
			}
		}
		if current.Type == "deskmation.webhookTrigger" {
			mode, _ := current.Parameters["authentication"].(string)
			if mode == "none" || mode == "" || mode == "basic" && credType != "httpBasicAuth" || mode == "header" && credType != "httpHeaderAuth" {
				continue
			}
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
		if cred.Type != credType {
			err = fmt.Errorf("The selected credential has a different type. Select a %s credential", credType)
			break
		}
		execCtx.SetCredential(credID, cred.Data)
		hasCredential = true
	}
	if err == nil {
		handler, lookupErr := e.registry.Get(current.Type)
		err = lookupErr
		if err == nil {
			current.Parameters, err = node.PrepareParameters(handler.Descriptor().Properties, current.Parameters, hasCredential)
		}
		if err == nil {
			current.Parameters, err = node.ResolveTypedParameters(handler.Descriptor().Properties, current.Parameters, input, execCtx, hasCredential)
		}
		if err == nil {
			notify()
			if options.ResumeWait != nil && options.ResumeWait.NodeID == current.ID && options.ResumeWait.Scope == options.Scope {
				result = resumeNode(result, input, options)
				notify()
				return result
			}
			if current.Type == "deskmation.wait" && options.Durable {
				waiting, waitErr := prepareWait(ctx, execCtx, current, input, options)
				if waitErr != nil {
					err = waitErr
				} else if waiting != nil {
					options.State.Wait = waiting
					result.Status = "waiting"
					if !waiting.Until.IsZero() {
						result.WaitingUntil = waiting.Until.Format(time.RFC3339Nano)
					}
					notify()
					return result
				}
			}
			if err != nil {
				result.Status = "error"
				result.Error = err.Error()
				notify()
				return result
			}
			if current.Type == "deskmation.wait" {
				result.Status = "waiting"
				if duration, err := wait.Duration(ctx, execCtx, &current, input); err == nil {
					result.WaitingUntil = time.Now().Add(max(0, duration)).Format(time.RFC3339Nano)
				}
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
				var waiting *model.ChildWaitingError
				if errors.As(err, &waiting) {
					break
				}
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
	var childWait *model.ChildWaitingError
	if options.Durable && errors.As(err, &childWait) {
		options.State.Wait = &model.WaitCheckpoint{NodeID: current.ID, Scope: options.Scope, Mode: "child", ChildExecutionID: childWait.ExecutionID}
		result.Status = "waiting"
		result.SubExecutionID = childWait.ExecutionID
		notify()
		return result
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil {
		model.PairOutputs(result.Data, input)
		if _, outputErr := json.Marshal(result.Data); outputErr != nil {
			err = fmt.Errorf("Output data is not valid JSON: %w", outputErr)
			result.Data = nil
		}
	}
	result.ExecutionTime = time.Since(start)
	result.Logs = execCtx.GetNodeLogs(current.ID)
	result.SubExecutionID = execCtx.GetSubExecutionID(current.ID)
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
