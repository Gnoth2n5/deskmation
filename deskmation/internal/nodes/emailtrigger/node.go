package emailtrigger

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
)

func init() { node.Register(&EmailTriggerNode{}) }

type EmailTriggerNode struct{}

func (*EmailTriggerNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.emailTrigger", Name: "Email Trigger (IMAP)", Category: "trigger", Icon: "Mail", Description: "Receive unread mail and attachments. Activate the workflow to poll its mailbox.", SupportedCredentials: []string{"imap"}, Outputs: []string{"main"}, Properties: []model.PropertyDefinition{
		{Name: "mailbox", DisplayName: "Mailbox", Type: "string", Default: "INBOX", Required: true},
		{Name: "pollInterval", DisplayName: "Poll interval (seconds)", Type: "number", Default: 60},
		{Name: "markAsRead", DisplayName: "Mark as read after success", Type: "boolean", Default: false},
	}}
}
func (*EmailTriggerNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil || len(execution.TriggerData) == 0 {
		return nil, fmt.Errorf("Listen for an email or activate the workflow")
	}
	return [][]model.Item{execution.TriggerData}, nil
}
