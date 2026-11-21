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
		Description: "Start a workflow on a schedule",
		Icon:        "Clock",
		Outputs:     []string{"main"},
		Properties:  Properties,
	}
}
