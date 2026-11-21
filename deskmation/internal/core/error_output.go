package core

import "deskmation/internal/model"

func continues(current model.Node) bool {
	return current.OnError == "continue" || current.OnError == "errorOutput"
}

func finishErrorOutput(result *model.NodeExecutionResult, current model.Node, input []model.Item) {
	if current.OnError != "errorOutput" {
		return
	}
	count := len(result.OutputNames)
	if count > 0 && result.OutputNames[count-1] == "error" {
		count--
	} else {
		result.OutputNames = append(result.OutputNames, "error")
	}
	if result.Status == "error" {
		result.Data = make([][]model.Item, count+1)
		item := model.Item{JSON: map[string]interface{}{"error": result.Error, "nodeId": current.ID, "details": result.ErrorData}, PairedItem: model.PairAll(input)}
		result.Data[count] = []model.Item{item}
	} else if result.Status == "success" || result.Status == "skipped" {
		for len(result.Data) < count+1 {
			result.Data = append(result.Data, []model.Item{})
		}
	}
}
