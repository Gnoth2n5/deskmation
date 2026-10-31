package ifcondition

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&IfConditionNode{})
}

// IfConditionNode rẽ nhánh điều kiện với 2 cổng ra: index 0 (True), index 1 (False)
type IfConditionNode struct{}

func (n *IfConditionNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.if",
		Name:        "If Condition",
		Category:    "logic",
		Description: "Rẽ nhánh workflow theo điều kiện (True/False) dựa trên dữ liệu đầu vào",
		Icon:        "GitFork",
		Outputs:     []string{"true", "false"},
		Properties:  Properties,
	}
}
