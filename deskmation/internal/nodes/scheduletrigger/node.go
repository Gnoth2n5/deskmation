package scheduletrigger

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&ScheduleTriggerNode{})
}

// ScheduleTriggerNode kích hoạt workflow tự động theo lịch hẹn hoặc cron
type ScheduleTriggerNode struct{}

func (n *ScheduleTriggerNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.scheduleTrigger",
		Name:        "Schedule Trigger",
		Category:    "trigger",
		Description: "Kích hoạt tự động theo khoảng thời gian định kỳ hoặc biểu thức Cron",
		Icon:        "Clock",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}
