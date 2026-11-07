package switchnode

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes/ifcondition"
	"fmt"
)

func (n *SwitchNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	rawRules, _ := current.Parameters["rules"].([]interface{})
	count := 5
	if current.TypeVersion >= 2 {
		count = len(rawRules) + 1
	}
	output := make([][]model.Item, count)
	for i := range output {
		output[i] = []model.Item{}
	}
	allMatches, _ := current.Parameters["allMatchingOutputs"].(bool)
	for _, item := range input {
		matched := false
		for i, raw := range rawRules {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			row, ok := raw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("Routing rules must contain objects")
			}
			field, _ := row["field"].(string)
			operation, _ := row["operation"].(string)
			if operation == "" {
				operation = "equals"
			}
			kind, _ := row["type"].(string)
			ignoreCase, _ := row["ignoreCase"].(bool)
			match, err := ifcondition.EvaluateCondition(item, input, execCtx, ifcondition.ConditionRule{Field: field, Operation: operation, Value: row["value"], DataType: kind, IgnoreCase: ignoreCase})
			if err != nil {
				return nil, err
			}
			if !match {
				continue
			}
			index := i
			if current.TypeVersion < 2 {
				index = node.ToInt(row["output"], i)
				if index < 0 || index > 3 {
					index = 3
				}
			}
			output[index] = append(output[index], item)
			matched = true
			if current.TypeVersion < 2 || !allMatches {
				break
			}
		}
		if !matched {
			output[count-1] = append(output[count-1], item)
		}
	}
	return output, nil
}
