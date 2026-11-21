package discord

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	nodeutil "deskmation/internal/node"
)

// Execute thực hiện gửi thông báo tới Discord Webhook
func (n *DiscordNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	// 1. Resolve webhook URL
	webhookURL := ""
	if node.Credentials != nil {
		if credID, ok := node.Credentials["discordWebhook"]; ok && credID != "" && execCtx != nil {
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
		return nil, fmt.Errorf("Discord webhookUrl is required (configure via credential or parameters)")
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: map[string]interface{}{}}}
	}

	rawContent, _ := node.Parameters["content"].(string)
	rawUsername, _ := node.Parameters["username"].(string)
	rawAvatarURL, _ := node.Parameters["avatarUrl"].(string)
	tts, _ := node.Parameters["tts"].(bool)

	var outputItems []model.Item
	for _, item := range itemsToProcess {
		content, err := expr.EvaluateString(rawContent, item, inputItems, execCtx)
		if err != nil {
			content = rawContent
		}
		payload := map[string]interface{}{
			"content": content,
		}
		for _, field := range []string{"embeds", "allowedMentions"} {
			value, err := nodeutil.ResolveJSON(node.Parameters[field], item, inputItems, execCtx)
			if err != nil {
				return nil, err
			}
			if value != nil {
				if field == "embeds" {
					if _, ok := value.([]interface{}); !ok {
						return nil, fmt.Errorf("Embeds must contain a JSON array")
					}
				} else if _, ok := value.(map[string]interface{}); !ok {
					return nil, fmt.Errorf("Allowed mentions must contain a JSON object")
				}
				key := field
				if field == "allowedMentions" {
					key = "allowed_mentions"
				}
				payload[key] = value
			}
		}
		sendBinary, _ := node.Parameters["sendBinary"].(bool)
		if strings.TrimSpace(content) == "" && payload["embeds"] == nil && !sendBinary {
			return nil, fmt.Errorf("Add message text, embeds, or a file")
		}
		if rawUsername != "" {
			uname, err := expr.EvaluateString(rawUsername, item, inputItems, execCtx)
			if err == nil && strings.TrimSpace(uname) != "" {
				payload["username"] = strings.TrimSpace(uname)
			}
		}
		if rawAvatarURL != "" {
			aurl, err := expr.EvaluateString(rawAvatarURL, item, inputItems, execCtx)
			if err == nil && strings.TrimSpace(aurl) != "" {
				payload["avatar_url"] = strings.TrimSpace(aurl)
			}
		}
		if tts {
			payload["tts"] = true
		}

		retry, _ := node.Parameters["retryOnRateLimit"].(bool)
		var statusCode int
		var respBody []byte
		if sendBinary {
			property, _ := node.Parameters["binaryProperty"].(string)
			if property == "" {
				property = "data"
			}
			file, exists := item.Binary[property]
			if !exists {
				return nil, fmt.Errorf("Connect binary input %q before sending a file", property)
			}
			data, marshalErr := json.Marshal(payload)
			if marshalErr != nil {
				return nil, marshalErr
			}
			statusCode, respBody, err = nodeutil.PostMultipart(ctx, webhookURL, map[string]string{"payload_json": string(data)}, "files[0]", file.FilePath, retry)
		} else {
			statusCode, respBody, err = nodeutil.PostJSON(ctx, webhookURL, payload, retry)
		}
		if err != nil {
			return nil, err
		}

		if statusCode >= 400 {
			return nil, fmt.Errorf("discord webhook error (status %d): %s", statusCode, string(respBody))
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"success":    true,
				"statusCode": statusCode,
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}
