package core

import "deskmation/internal/model"

// OutputItems rebuilds terminal output after history is read from storage.
func (e *Engine) OutputItems(result *model.ExecutionResult) ([]model.Item, error) {
	if result.Workflow == nil {
		return nil, nil
	}
	g, err := e.graph(result.Workflow)
	if err != nil {
		return nil, err
	}
	active := map[string]bool{}
	for id := range result.NodeResults {
		active[id] = true
	}
	for id := range active {
		for member := range g.loopBodies[id] {
			delete(active, member)
		}
	}
	ctx := model.NewExecutionContext(result.Workflow)
	ctx.RunOutputs = result.RunOutputs
	output := []model.Item{}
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
			for port, items := range result.NodeResults[id].Data {
				output = append(output, ctx.LinkInputs(items, []model.InputSource{{NodeID: id, OutputIndex: port, Data: items}})...)
			}
		}
	}
	return output, nil
}
