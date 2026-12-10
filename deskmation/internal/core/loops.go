package core

import (
	"context"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes/loop"
	"fmt"
	"maps"
	"strings"
	"time"
)

func (g *executionGraph) descendants(starts []string, stop string) map[string]bool {
	found := map[string]bool{}
	queue := append([]string{}, starts...)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if id == stop || found[id] {
			continue
		}
		found[id] = true
		queue = append(queue, g.children[id]...)
	}
	return found
}

func (g *executionGraph) configureLoops(wf *model.Workflow) error {
	originalChildren := g.children
	g.loopBodies = map[string]map[string]bool{}
	g.loopReturns = map[string][]inputLink{}
	for _, id := range g.order {
		if g.nodes[id].Type != "deskmation.loop" {
			continue
		}
		start := []string{}
		done := []string{}
		for output, targets := range wf.Connections[id]["main"] {
			for _, target := range targets {
				if output == 1 {
					start = append(start, target.Node)
				} else if output == 0 {
					done = append(done, target.Node)
				} else {
					return fmt.Errorf("Loop has only done and loop outputs")
				}
			}
		}
		body := g.descendants(start, id)
		after := g.descendants(done, id)
		for node := range body {
			if after[node] {
				return fmt.Errorf("Loop body and done branches must stay separate")
			}
		}
		keep := []inputLink{}
		for _, link := range g.parents[id] {
			if body[link.source] || (link.source == id && link.output == 1) {
				if link.target.Index != 0 {
					return fmt.Errorf("Return the loop body to input 0")
				}
				g.loopReturns[id] = append(g.loopReturns[id], link)
			} else {
				keep = append(keep, link)
			}
		}
		if len(body) > 0 && len(g.loopReturns[id]) == 0 {
			return fmt.Errorf("Connect the final loop body output back to the Loop Over Items node")
		}
		if len(body) > 0 && len(keep) == 0 {
			return fmt.Errorf("Connect an input from outside the loop body")
		}
		g.parents[id] = keep
		g.loopBodies[id] = body
	}
	g.children = map[string][]string{}
	removed := map[string]map[string]int{}
	for target, links := range g.loopReturns {
		for _, link := range links {
			if removed[link.source] == nil {
				removed[link.source] = map[string]int{}
			}
			removed[link.source][target]++
		}
	}
	for _, source := range g.order {
		for _, target := range originalChildren[source] {
			if removed[source][target] > 0 {
				removed[source][target]--
				continue
			}
			g.children[source] = append(g.children[source], target)
		}
	}
	for id, body := range g.loopBodies {
		ancestors := map[string]bool{}
		queue := []string{id}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			for _, link := range g.parents[current] {
				if !ancestors[link.source] {
					ancestors[link.source] = true
					queue = append(queue, link.source)
				}
			}
		}
		for member := range body {
			for _, link := range g.parents[member] {
				if link.source != id && !body[link.source] && !ancestors[link.source] {
					return fmt.Errorf("Loop body inputs must come from the loop, its ancestors, or its body")
				}
			}
		}
	}
	for id, body := range g.loopBodies {
		for other, otherBody := range g.loopBodies {
			if id == other || body[other] || otherBody[id] {
				continue
			}
			for member := range body {
				if otherBody[member] {
					return fmt.Errorf("Separate loop bodies cannot share nodes")
				}
			}
		}
	}
	return nil
}

func (e *Engine) runSubset(ctx context.Context, g *executionGraph, included, roots map[string]bool, execution *model.ExecutionContext, options RunOptions, result *model.ExecutionResult, aggregate bool) (map[string]bool, error) {
	active := maps.Clone(included)
	for id := range included {
		for member := range g.loopBodies[id] {
			delete(active, member)
		}
	}
	pending := map[string]int{}
	queue := []string{}
	for _, id := range g.order {
		if !active[id] {
			continue
		}
		for _, link := range g.parents[id] {
			if active[link.source] {
				pending[id]++
			}
		}
		if pending[id] == 0 {
			queue = append(queue, id)
			if options.PreviousOnly {
				roots[id] = true
			}
		}
	}
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			result.Status = "cancelled"
			result.Error = err.Error()
			return active, err
		}
		id := queue[0]
		queue = queue[1:]
		input := []model.Item{}
		sources := []model.InputSource{}
		for _, link := range g.parents[id] {
			items := execution.GetNodeOutput(link.source, link.output)
			input = append(input, items...)
			if active[link.source] || execution.HasNodeOutput(link.source) {
				sources = append(sources, model.InputSource{NodeID: link.source, OutputIndex: link.output, InputIndex: link.target.Index, Data: items})
			}
		}
		current := g.nodes[id]
		completed := map[string]bool{}
		if options.State != nil {
			if options.State.Completed[options.Scope] == nil {
				options.State.Completed[options.Scope] = map[string]bool{}
			}
			completed = options.State.Completed[options.Scope]
		}
		_, cached := options.SeedOutputs[id]
		if completed[id] {
			// The checkpoint already contains this node's output.
		} else if (!options.PreviousOnly || !cached) && (roots[id] || len(input) > 0) {
			var record model.NodeExecutionResult
			if current.Type == "deskmation.loop" {
				record = e.runLoop(ctx, g, execution, current, input, sources, options, result)
			} else {
				record = e.executeNode(ctx, execution, current, input, sources, options)
			}
			if record.Status == "waiting" {
				storeWaitingResult(result, record, options)
				return active, nil
			}
			execution.SetNodeOutput(id, record.Data)
			addNodeResult(result, record, aggregate)
			if record.Status == "cancelled" || (record.Status == "error" && !continues(current)) {
				result.Status = record.Status
				result.Error = record.Error
				return active, nil
			}
		} else if !options.PreviousOnly || !cached {
			record := model.NodeExecutionResult{NodeID: id, NodeName: current.Name, Status: "skipped", InputData: []model.Item{}}
			execution.SetNodeOutput(id, nil)
			addNodeResult(result, record, aggregate)
			if options.OnNode != nil {
				options.OnNode(record)
			}
		}
		completed[id] = true
		for _, child := range g.children[id] {
			if active[child] {
				pending[child]--
				if pending[child] == 0 {
					queue = append(queue, child)
				}
			}
		}
	}
	return active, nil
}

func addNodeResult(result *model.ExecutionResult, current model.NodeExecutionResult, aggregate bool) {
	previous, exists := result.NodeResults[current.NodeID]
	if !aggregate || !exists {
		result.NodeResults[current.NodeID] = current
		return
	}
	current.RunCount += previous.RunCount
	current.ExecutionTime += previous.ExecutionTime
	current.InputData = append(previous.InputData, current.InputData...)
	current.Logs = append(previous.Logs, current.Logs...)
	if current.Status == "skipped" && previous.Status == "success" {
		current.Status = "success"
	}
	for len(previous.Data) < len(current.Data) {
		previous.Data = append(previous.Data, []model.Item{})
	}
	for index, items := range current.Data {
		previous.Data[index] = append(previous.Data[index], items...)
	}
	current.Data = previous.Data
	sources := append([]model.InputSource{}, previous.InputSources...)
	for _, source := range current.InputSources {
		found := false
		for index := range sources {
			prior := &sources[index]
			if prior.NodeID == source.NodeID && prior.OutputIndex == source.OutputIndex && prior.InputIndex == source.InputIndex {
				prior.Data = append(prior.Data, source.Data...)
				found = true
				break
			}
		}
		if !found {
			sources = append(sources, source)
		}
	}
	current.InputSources = sources
	result.NodeResults[current.NodeID] = current
}

func (e *Engine) runLoop(ctx context.Context, g *executionGraph, execution *model.ExecutionContext, current model.Node, input []model.Item, sources []model.InputSource, options RunOptions, result *model.ExecutionResult) model.NodeExecutionResult {
	started := time.Now()
	key := options.Scope + "/" + current.ID
	var state *model.LoopCheckpoint
	if options.State != nil {
		state = options.State.Loops[key]
	}
	if state == nil {
		initial := options
		initial.OnNode = nil
		record := e.executeNode(ctx, execution, current, input, sources, initial)
		if record.Status != "success" || record.Pinned {
			if options.OnNode != nil {
				options.OnNode(record)
			}
			return record
		}
		input = record.InputData
		if current.ExecuteOnce && len(input) > 1 {
			input = input[:1]
		}
		size, count, err := loop.Limits(current, len(input))
		if err != nil {
			record.Status = "error"
			record.Error = err.Error()
			return record
		}
		state = &model.LoopCheckpoint{Dynamic: current.Parameters["reset"] == true || strings.Contains(fmt.Sprint(current.Parameters["reset"]), "{{"), Record: record, Input: input, Output: []model.Item{}, BatchSize: size, Count: count}
		if options.State != nil {
			options.State.Loops[key] = state
		}
	}
	record := state.Record
	record.Status = "running"
	if options.OnNode != nil {
		options.OnNode(record)
	}
	if !state.Dynamic && state.Position == 0 && state.Iteration > 0 {
		state.Position = state.Iteration * state.BatchSize
	}
	limit := node.ToInt(current.Parameters["maxIterations"], 1000)
	for state.Position < len(state.Input) {
		if state.Iteration >= limit {
			record.Status = "error"
			record.Error = "The loop reached its maximum iterations"
			break
		}
		if err := ctx.Err(); err != nil {
			record.Status = "cancelled"
			record.Error = err.Error()
			break
		}
		batch := state.Input[state.Position:min(state.Position+state.BatchSize, len(state.Input))]
		if !state.Started {
			for id := range g.loopBodies[current.ID] {
				execution.ClearNodeOutput(id)
			}
			execution.SetNodeOutput(current.ID, [][]model.Item{{}, batch})
			state.Started = true
		}
		body := options
		body.PreviousOnly = false
		body.SeedOutputs = nil
		body.Scope = fmt.Sprintf("%s/%d", key, state.Iteration)
		_, err := e.runSubset(ctx, g, g.loopBodies[current.ID], map[string]bool{}, execution, body, result, true)
		if result.Status == "waiting" {
			record.Status = "waiting"
			record.RunCount = state.Iteration
			record.ExecutionTime = time.Since(started)
			return record
		}
		if err != nil || result.Status == "error" || result.Status == "cancelled" {
			record.Status = result.Status
			record.Error = result.Error
			break
		}
		feedback := []model.Item{}
		if len(g.loopReturns[current.ID]) == 0 {
			feedback = append(feedback, batch...)
		} else {
			for _, link := range g.loopReturns[current.ID] {
				items := execution.GetNodeOutput(link.source, link.output)
				feedback = append(feedback, execution.LinkInputs(items, []model.InputSource{{NodeID: link.source, OutputIndex: link.output, Data: items}})...)
			}
		}
		if options.State != nil {
			delete(options.State.Completed, body.Scope)
		}
		state.Output = append(state.Output, feedback...)
		reset := false
		if state.Dynamic {
			item := model.Item{}
			if len(feedback) > 0 {
				item = feedback[0]
			}
			value, err := expr.EvaluateValue(current.Parameters["reset"], item, feedback, execution)
			if err != nil {
				record.Status = "error"
				record.Error = err.Error()
				break
			}
			var ok bool
			reset, ok = value.(bool)
			if !ok {
				record.Status = "error"
				record.Error = "Loop reset must evaluate to a boolean"
				break
			}
		}
		state.Position += state.BatchSize
		if reset {
			state.Input = feedback
			state.Position = 0
		}
		state.Iteration++
		state.Started = false
	}
	if record.Status == "running" {
		record.Status = "success"
	}
	record.RunCount = state.Iteration
	record.Data = [][]model.Item{state.Output, state.Input}
	if record.Status == "error" && continues(current) {
		result.Status = "running"
		result.Error = ""
		record.Data[0] = []model.Item{{JSON: map[string]interface{}{"error": record.Error}}}
	}
	record.ExecutionTime += time.Since(started)
	if options.State != nil {
		delete(options.State.Loops, key)
	}
	finishErrorOutput(&record, current, state.Input)
	if options.OnNode != nil {
		options.OnNode(record)
	}
	return record
}
