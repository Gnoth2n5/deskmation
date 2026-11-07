package slack

import (
		"context"
	"encoding/json"
	"fmt"
		"net/http"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
 nodeutil "deskmation/internal/node"
)

// Execute thực hiện gửi thông báo tới Slack Incoming Webhook
func (n *SlackNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	// 1. Resolve webhook URL
	webhookURL := ""
	if node.Credentials != nil {
		if credID, ok := node.Credentials["slackWebhook"]; ok && credID != "" && execCtx != nil {
			if credData := execCtx.GetCredential(credID); credData != nil {
				if u, ok := credData["webhookUrl"].(string); ok && strings.TrimSpace(u) != "" {
					webhookURL = strings.TrimSpace(u)
				}
			}
		}
	}
	if webhookURL == "" {
		if rawURL, ok := node.Parameters["webhookUrl"].(string); ok && rawURL != "" {
			evalURL, err := expr.EvaluateString(rawURL, currentItem, inputItems, execCtx)
			if err == nil {
				webhookURL = strings.TrimSpace(evalURL)
			} else {
				webhookURL = strings.TrimSpace(rawURL)
			}
		}
	}
	if webhookURL == "" {
		return nil, fmt.Errorf("Slack webhookUrl is required (configure via credential or parameters)")
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: map[string]interface{}{}}}
	}

	rawText, _ := node.Parameters["text"].(string)
	rawChannel, _ := node.Parameters["channel"].(string)
	rawUsername, _ := node.Parameters["username"].(string)
	rawIconEmoji, _ := node.Parameters["iconEmoji"].(string)

	var outputItems []model.Item
	for _, item := range itemsToProcess {
		text, err := expr.EvaluateString(rawText, item, inputItems, execCtx)
		if err != nil {
			text = rawText
		}
		if strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("Slack message text cannot be empty")
		}

		payload := map[string]interface{}{
			"text": text,
		}
		if rawChannel != "" {
			ch, err := expr.EvaluateString(rawChannel, item, inputItems, execCtx)
			if err == nil && strings.TrimSpace(ch) != "" {
				payload["channel"] = strings.TrimSpace(ch)
			}
		}
		if rawUsername != "" {
			uname, err := expr.EvaluateString(rawUsername, item, inputItems, execCtx)
			if err == nil && strings.TrimSpace(uname) != "" {
				payload["username"] = strings.TrimSpace(uname)
			}
		}
		if rawIconEmoji != "" {
			emoji, err := expr.EvaluateString(rawIconEmoji, item, inputItems, execCtx)
			if err == nil && strings.TrimSpace(emoji) != "" {
				payload["icon_emoji"] = strings.TrimSpace(emoji)
			}
		}

    retry, _ := node.Parameters["retryOnRateLimit"].(bool)
  statusCode, respBody, err := nodeutil.PostJSON(ctx, webhookURL, payload, retry)
  if err != nil { return nil, err }


		respStr := string(respBody)
		if statusCode >= 400 || (respStr != "ok" && !strings.Contains(respStr, `"ok":true`)) {
			return nil, fmt.Errorf("slack webhook error (status %d): %s", statusCode, respStr)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"success":  true,
				"response": respStr,
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}

