package discord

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
		if strings.TrimSpace(content) == "" {
			return nil, fmt.Errorf("Discord message content cannot be empty")
		}

		payload := map[string]interface{}{
			"content": content,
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

		bodyBytes, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to encode discord payload: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, fmt.Errorf("failed to create discord request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := defaultHTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("discord webhook request failed: %w", err)
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("discord webhook error (status %d): %s", resp.StatusCode, string(respBody))
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"success":    true,
				"statusCode": resp.StatusCode,
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}

