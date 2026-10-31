package httprequest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"deskmation/internal/model"
)

// Execute thực thi HTTP Request với hỗ trợ tiêm Credentials và Retry Policy
func (n *HTTPRequestNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	url, _ := node.Parameters["url"].(string)
	if url == "" {
		url = "https://httpbin.org/json"
	}

	method, _ := node.Parameters["method"].(string)
	if method == "" {
		method = "GET"
	}
	method = strings.ToUpper(method)

	// Body parsing
	var bodyReader io.Reader
	if sendBody, _ := node.Parameters["sendBody"].(bool); sendBody {
		if rawBody, ok := node.Parameters["body"].(string); ok && rawBody != "" {
			bodyReader = strings.NewReader(rawBody)
		}
	}

	// Retry settings
	retryOnFail, _ := node.Parameters["retryOnFail"].(bool)
	maxRetries := 1
	retryDelay := 1000 * time.Millisecond

	if retryOnFail {
		if r, ok := node.Parameters["maxRetries"].(float64); ok && r > 0 {
			maxRetries = int(r) + 1
		} else if r, ok := node.Parameters["maxRetries"].(int); ok && r > 0 {
			maxRetries = r + 1
		} else {
			maxRetries = 4 // 1 initial + 3 retries
		}

		if d, ok := node.Parameters["retryDelayMs"].(float64); ok && d > 0 {
			retryDelay = time.Duration(d) * time.Millisecond
		}
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	var lastErr error
	var resp *http.Response

	// Vòng lặp Retry
	for attempt := 1; attempt <= maxRetries; attempt++ {
		// Kiểm tra context cancellation trước mỗi lần request
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Tạo body buffer mới cho mỗi lượt attempt
		var reqBody io.Reader
		if bodyReader != nil {
			if seeker, ok := bodyReader.(io.Seeker); ok {
				_, _ = seeker.Seek(0, io.SeekStart)
				reqBody = bodyReader
			} else if rawBody, ok := node.Parameters["body"].(string); ok {
				reqBody = strings.NewReader(rawBody)
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
		if err != nil {
			return nil, fmt.Errorf("không thể tạo HTTP request: %w", err)
		}

		// Thiết lập headers mặc định
		req.Header.Set("User-Agent", "Deskmation/1.0")
		if method == "POST" || method == "PUT" || method == "PATCH" {
			req.Header.Set("Content-Type", "application/json")
		}

		// Custom Headers
		if headersRaw, ok := node.Parameters["headers"].(string); ok && headersRaw != "" {
			var customHeaders map[string]string
			if err := json.Unmarshal([]byte(headersRaw), &customHeaders); err == nil {
				for k, v := range customHeaders {
					req.Header.Set(k, v)
				}
			}
		}

		// Inject Credentials nếu node được liên kết credential
		n.injectCredentials(execCtx, node, req)

		resp, err = client.Do(req)
		if err == nil && resp.StatusCode < 500 {
			// Thành công hoặc mã 2xx/3xx/4xx (không phải server error 5xx)
			lastErr = nil
			break
		}

		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("HTTP error status code: %d", resp.StatusCode)
			resp.Body.Close()
		}

		if attempt < maxRetries {
			execCtx.AppendNodeLog(node.ID, fmt.Sprintf("Request lần %d thất bại (%v). Thử lại sau %v...", attempt, lastErr, retryDelay))
			select {
			case <-time.After(retryDelay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("HTTP request tới %s thất bại sau %d lần thử: %w", url, maxRetries, lastErr)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("không thể đọc response body: %w", err)
	}

	var jsonBody interface{}
	if err := json.Unmarshal(respBytes, &jsonBody); err != nil {
		jsonBody = string(respBytes)
	}

	resultItem := model.Item{
		JSON: map[string]interface{}{
			"statusCode": resp.StatusCode,
			"headers":    resp.Header,
			"data":       jsonBody,
		},
	}

	return [][]model.Item{{resultItem}}, nil
}

// injectCredentials tiêm token/header/basic auth vào request
func (n *HTTPRequestNode) injectCredentials(execCtx *model.ExecutionContext, node *model.Node, req *http.Request) {
	if node.Credentials == nil || execCtx == nil {
		return
	}

	// 1. Bearer Auth
	if credID, ok := node.Credentials["httpBearerAuth"]; ok && credID != "" {
		if credData := execCtx.GetCredential(credID); credData != nil {
			if token, ok := credData["token"].(string); ok && token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}
	}

	// 2. Header Auth
	if credID, ok := node.Credentials["httpHeaderAuth"]; ok && credID != "" {
		if credData := execCtx.GetCredential(credID); credData != nil {
			headerName, _ := credData["name"].(string)
			headerValue, _ := credData["value"].(string)
			if headerName != "" && headerValue != "" {
				req.Header.Set(headerName, headerValue)
			}
		}
	}

	// 3. Basic Auth
	if credID, ok := node.Credentials["httpBasicAuth"]; ok && credID != "" {
		if credData := execCtx.GetCredential(credID); credData != nil {
			user, _ := credData["user"].(string)
			pass, _ := credData["password"].(string)
			if user != "" || pass != "" {
				auth := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
				req.Header.Set("Authorization", "Basic "+auth)
			}
		}
	}
}
