package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	nodeutil "deskmation/internal/node"
)

// Execute thực hiện gửi tin nhắn qua Telegram Bot API
func (n *TelegramNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	// 1. Resolve botToken
	botToken := ""
	if node.Credentials != nil {
		if credID, ok := node.Credentials["telegramApi"]; ok && credID != "" && execCtx != nil {
			if credData := execCtx.GetCredential(credID); credData != nil {
				for _, key := range []string{"botToken", "token", "accessToken"} {
					if tok, ok := credData[key].(string); ok && strings.TrimSpace(tok) != "" {
						botToken = strings.TrimSpace(tok)
						break
					}
				}
			}
		}
	}
	if botToken == "" {
		if rawTok, ok := node.Parameters["botToken"].(string); ok && rawTok != "" {
			evalTok, err := expr.EvaluateString(rawTok, currentItem, inputItems, execCtx)
			if err == nil {
				botToken = strings.TrimSpace(evalTok)
			} else {
				botToken = strings.TrimSpace(rawTok)
			}
		}
	}
	if botToken == "" {
		return nil, fmt.Errorf("Telegram botToken is required (configure via credential or parameters)")
	}

	// 2. Base API URL (supports override for testing or self-hosted API)
	apiBase, _ := node.Parameters["apiEndpoint"].(string)
	if strings.TrimSpace(apiBase) == "" {
		apiBase = "https://api.telegram.org"
	}
	apiBase = strings.TrimRight(apiBase, "/")

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: map[string]interface{}{}}}
	}

	rawChatID, _ := node.Parameters["chatId"].(string)
	rawText, _ := node.Parameters["text"].(string)
	parseMode, _ := node.Parameters["parseMode"].(string)
	if parseMode == "" {
		parseMode = "HTML"
	}
	disableNotification, _ := node.Parameters["disableNotification"].(bool)
	operation, _ := node.Parameters["operation"].(string)
	if operation == "" {
		operation = "sendMessage"
	}
	if operation != "sendMessage" && operation != "sendDocument" && operation != "sendPhoto" {
		return nil, fmt.Errorf("Select a supported Telegram operation")
	}

	var outputItems []model.Item
	for _, item := range itemsToProcess {
		chatID, err := expr.EvaluateString(rawChatID, item, inputItems, execCtx)
		if err != nil {
			chatID = rawChatID
		}
		chatID = strings.TrimSpace(chatID)
		if chatID == "" {
			return nil, fmt.Errorf("Telegram chatId is required")
		}

		text, err := expr.EvaluateString(rawText, item, inputItems, execCtx)
		if err != nil {
			text = rawText
		}

		payload := map[string]interface{}{
			"chat_id": chatID,
			"text":    text,
		}
		for _, field := range []string{"replyParameters", "replyMarkup"} {
			value, err := nodeutil.ResolveJSON(node.Parameters[field], item, inputItems, execCtx)
			if err != nil {
				return nil, err
			}
			if value != nil {
				if _, ok := value.(map[string]interface{}); !ok {
					return nil, fmt.Errorf("%s must contain a JSON object", field)
				}
				key := "reply_parameters"
				if field == "replyMarkup" {
					key = "reply_markup"
				}
				payload[key] = value
			}
		}
		if parseMode != "None" && parseMode != "" {
			payload["parse_mode"] = parseMode
		}
		if disableNotification {
			payload["disable_notification"] = true
		}

		url := fmt.Sprintf("%s/bot%s/%s", apiBase, botToken, operation)
		retry, _ := node.Parameters["retryOnRateLimit"].(bool)
		var statusCode int
		var respBody []byte
		if operation == "sendMessage" {
			if strings.TrimSpace(text) == "" {
				return nil, fmt.Errorf("Message text is required")
			}
			statusCode, respBody, err = nodeutil.PostJSON(ctx, url, payload, retry)
		} else {
			delete(payload, "text")
			if text != "" {
				payload["caption"] = text
			}
			property, _ := node.Parameters["binaryProperty"].(string)
			if property == "" {
				property = "data"
			}
			file, exists := item.Binary[property]
			if !exists {
				return nil, fmt.Errorf("Connect binary input %q before sending a file", property)
			}
			fields := map[string]string{}
			for key, value := range payload {
				data, err := json.Marshal(value)
				if err != nil {
					return nil, err
				}
				if text, ok := value.(string); ok {
					fields[key] = text
				} else {
					fields[key] = string(data)
				}
			}
			field := "document"
			if operation == "sendPhoto" {
				field = "photo"
			}
			statusCode, respBody, err = nodeutil.PostMultipart(ctx, url, fields, field, file.FilePath, retry)
		}
		if err != nil {
			return nil, err
		}

		var respData map[string]interface{}
		_ = json.Unmarshal(respBody, &respData)

		if statusCode >= 400 || (respData != nil && respData["ok"] == false) {
			desc, _ := respData["description"].(string)
			if desc == "" {
				desc = string(respBody)
			}
			return nil, fmt.Errorf("telegram API error (status %d): %s", statusCode, desc)
		}

		if respData == nil {
			respData = map[string]interface{}{
				"success": true,
				"raw":     string(respBody),
			}
		}

		outputItems = append(outputItems, model.Item{JSON: respData})
	}

	return [][]model.Item{outputItems}, nil
}
