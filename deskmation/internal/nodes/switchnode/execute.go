package switchnode

import (
	"context"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/nodes/ifcondition"
)

type switchRule struct {
	output    int
	field     string
	operation string
	value     string
}

// Execute phân nhánh từng item vào cổng tương ứng
func (n *SwitchNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	// 5 output ports: 0, 1, 2, 3, fallback (index 4)
	outputs := make([][]model.Item, 5)
	for i := range outputs {
		outputs[i] = []model.Item{}
	}

	var rules []switchRule
	if rawRules, ok := node.Parameters["rules"].([]interface{}); ok {
		for i, rRaw := range rawRules {
			if rMap, ok := rRaw.(map[string]interface{}); ok {
				outIdx := i
				if oVal, ok := rMap["output"].(float64); ok {
					outIdx = int(oVal)
				} else if oVal, ok := rMap["output"].(int); ok {
					outIdx = oVal
				}
				if outIdx < 0 || outIdx > 3 {
					outIdx = 3
				}

				f, _ := rMap["field"].(string)
				op, _ := rMap["operation"].(string)
				v, _ := rMap["value"].(string)
				if op == "" {
					op = "equals"
				}

				rules = append(rules, switchRule{
					output:    outIdx,
					field:     f,
					operation: op,
					value:     v,
				})
			}
		}
	}

	for _, item := range inputItems {
		matched := false

		for _, rule := range rules {
			expectedVal := rule.value
			if evalV, err := expr.EvaluateString(expectedVal, item, inputItems, execCtx); err == nil {
				expectedVal = evalV
			}

			if ifcondition.EvaluateSingle(item.JSON, rule.field, rule.operation, expectedVal) {
				outputs[rule.output] = append(outputs[rule.output], item)
				matched = true
				break
			}
		}

		if !matched {
			// Cổng fallback là index 4
			outputs[4] = append(outputs[4], item)
		}
	}

	return outputs, nil
}

