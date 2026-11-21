package desktopnotification

import (
	"context"
	"fmt"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"github.com/gen2brain/beeep"
)

// notifyFn cho phép mock trong unit test
var notifyFn = func(title, message string, sound bool) error {
	err := beeep.Notify(title, message, "")
	if sound {
		_ = beeep.Beep(beeep.DefaultFreq, beeep.DefaultDuration)
	}
	return err
}

// Execute gửi thông báo desktop
func (n *DesktopNotificationNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	rawTitle, _ := node.Parameters["title"].(string)
	if rawTitle == "" {
		rawTitle = "Deskmation"
	}
	rawMsg, _ := node.Parameters["message"].(string)
	sound := true
	if s, ok := node.Parameters["sound"].(bool); ok {
		sound = s
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		title, err := expr.EvaluateString(rawTitle, item, itemsToProcess, execCtx)
		if err != nil {
			return nil, err
		}
		msg, err := expr.EvaluateString(rawMsg, item, itemsToProcess, execCtx)
		if err != nil {
			return nil, err
		}
		title = strings.TrimSpace(title)
		msg = strings.TrimSpace(msg)

		if msg == "" {
			return nil, fmt.Errorf("Notification message is required")
		}

		err = notifyFn(title, msg, sound)
		if err != nil {
			return nil, fmt.Errorf("Notification could not be sent: %w", err)
		}
		sent := true

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"success":          true,
				"notificationSent": sent,
				"title":            title,
				"message":          msg,
				"sound":            sound,
				"timestamp":        time.Now().Format(time.RFC3339),
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}
