package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

var defaultHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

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
		if parseMode != "None" && parseMode != "" {
			payload["parse_mode"] = parseMode
		}
		if disableNotification {
			payload["disable_notification"] = true
		}

		bodyBytes, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to encode telegram request body: %w", err)
		}

		url := fmt.Sprintf("%s/bot%s/sendMessage", apiBase, botToken)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, fmt.Errorf("failed to create telegram request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := defaultHTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("telegram API request failed: %w", err)
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var respData map[string]interface{}
		_ = json.Unmarshal(respBody, &respData)

		if resp.StatusCode >= 400 || (respData != nil && respData["ok"] == false) {
			desc, _ := respData["description"].(string)
			if desc == "" {
				desc = string(respBody)
			}
			return nil, fmt.Errorf("telegram API error (status %d): %s", resp.StatusCode, desc)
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

