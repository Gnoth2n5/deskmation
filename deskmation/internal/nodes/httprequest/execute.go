package httprequest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	neturl "net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	nodeutil "deskmation/internal/node"
)

// Execute thực thi HTTP Request với hỗ trợ chế độ lặp từng item (Looping) qua Goroutine Worker Pool
func (n *HTTPRequestNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	executeMode, _ := node.Parameters["executeMode"].(string)

	// Nếu ở chế độ lặp từng item và có nhiều hơn 1 item đầu vào
	if executeMode == "eachItem" && len(inputItems) > 1 {
		return n.executeWithWorkerPool(ctx, execCtx, node, inputItems)
	}

	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	// Nếu bật chế độ tự động phân trang (Auto-Pagination)
	if paginate, _ := node.Parameters["paginate"].(bool); paginate {
		return n.executePaginated(ctx, execCtx, node, currentItem, inputItems)
	}

	resultItem, err := n.executeSingle(ctx, execCtx, node, currentItem, inputItems)
	if err != nil {
		return nil, err
	}

	items, err := responseItems(resultItem, node)
	return [][]model.Item{items}, err
}

// executeWithWorkerPool xử lý song song từng item qua Goroutines có kiểm soát số lượng luồng (Concurrency)
func (n *HTTPRequestNode) executeWithWorkerPool(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	concurrency := 5
	if c, ok := node.Parameters["concurrency"].(float64); ok && c >= 1 && c <= 10 {
		concurrency = int(c)
	} else if c, ok := node.Parameters["concurrency"].(int); ok && c >= 1 && c <= 10 {
		concurrency = c
	}
	if concurrency > len(inputItems) {
		concurrency = len(inputItems)
	}

	type workTask struct {
		index int
		item  model.Item
	}
	type workResult struct {
		index  int
		result []model.Item
		err    error
	}

	tasks := make(chan workTask, len(inputItems))
	results := make(chan workResult, len(inputItems))
	var wg sync.WaitGroup

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range tasks {
				select {
				case <-ctx.Done():
					results <- workResult{index: task.index, err: ctx.Err()}
					return
				default:
				}

				var items []model.Item
				var err error
				if paginate, _ := node.Parameters["paginate"].(bool); paginate {
					var output [][]model.Item
					output, err = n.executePaginated(ctx, execCtx, node, task.item, inputItems)
					if len(output) > 0 {
						items = output[0]
					}
				} else {
					var item model.Item
					item, err = n.executeSingle(ctx, execCtx, node, task.item, inputItems)
					if err == nil {
						items, err = responseItems(item, node)
					}
				}
				results <- workResult{index: task.index, result: items, err: err}
			}
		}()
	}

	for idx, it := range inputItems {
		tasks <- workTask{index: idx, item: it}
	}
	close(tasks)

	wg.Wait()
	close(results)

	outputList := make([][]model.Item, len(inputItems))
	for res := range results {
		if res.err != nil {
			return nil, fmt.Errorf("Item #%d failed: %w", res.index, res.err)
		}
		outputList[res.index] = res.result
	}

	items := []model.Item{}
	for _, result := range outputList {
		items = append(items, result...)
	}
	return [][]model.Item{items}, nil
}

// executeSingle thực hiện request đơn lẻ cho một item cụ thể
func (n *HTTPRequestNode) executeSingle(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, currentItem model.Item, allItems []model.Item) (model.Item, error) {
	url, _ := node.Parameters["url"].(string)
	if url == "" {
		url = "https://httpbin.org/json"
	}
	evaluatedURL, err := expr.EvaluateString(url, currentItem, allItems, execCtx)
	if err != nil {
		return model.Item{}, err
	}
	if evaluatedURL != "" {
		url = evaluatedURL
	}

	method, _ := node.Parameters["method"].(string)
	if method == "" {
		method = "GET"
	}
	method = strings.ToUpper(method)

	// Body parsing với hỗ trợ biểu thức động hoặc Multipart Upload
	var bodyReader io.Reader
	var multipartContentType string

	if sendBinary, _ := node.Parameters["sendBinary"].(bool); sendBinary {
		inputBinaryField, _ := node.Parameters["inputBinaryField"].(string)
		if inputBinaryField == "" {
			inputBinaryField = "data"
		}
		uploadField, _ := node.Parameters["binaryUploadField"].(string)
		if uploadField == "" {
			uploadField = "file"
		}
		uploadPath, _ := node.Parameters["binaryFilePath"].(string)
		evalPath, err := expr.EvaluateString(uploadPath, currentItem, allItems, execCtx)
		if err != nil {
			return model.Item{}, err
		}
		if evalPath != "" {
			uploadPath = evalPath
		}
		if uploadPath == "" {
			if bin, ok := currentItem.Binary[inputBinaryField]; ok && bin.FilePath != "" {
				uploadPath = bin.FilePath
			}
		}

		if uploadPath == "" {
			return model.Item{}, fmt.Errorf("Select a file or connect binary.data before uploading")
		}
		if uploadPath != "" {
			fileData, err := os.ReadFile(uploadPath)
			if err != nil {
				return model.Item{}, fmt.Errorf("Upload file could not be read: %w", err)
			}
			if err == nil {
				buf := &bytes.Buffer{}
				mpw := multipart.NewWriter(buf)
				part, err := mpw.CreateFormFile(uploadField, filepath.Base(uploadPath))
				if err == nil {
					_, _ = part.Write(fileData)
				}
				_ = mpw.Close()
				bodyReader = bytes.NewReader(buf.Bytes())
				multipartContentType = mpw.FormDataContentType()
			}
		}
	} else if sendBody, _ := node.Parameters["sendBody"].(bool); sendBody {
		if rawBody, ok := node.Parameters["body"].(string); ok && rawBody != "" {
			evaluatedBody, err := expr.EvaluateString(rawBody, currentItem, allItems, execCtx)
			if err != nil {
				return model.Item{}, err
			}
			bodyReader = strings.NewReader(evaluatedBody)
		}
	}

	bodyType, _ := node.Parameters["bodyContentType"].(string)
	if bodyType == "form" && bodyReader != nil {
		data, err := io.ReadAll(bodyReader)
		if err != nil {
			return model.Item{}, err
		}
		var fields map[string]interface{}
		if err := json.Unmarshal(data, &fields); err != nil {
			return model.Item{}, fmt.Errorf("Form body must contain a JSON object")
		}
		values := neturl.Values{}
		for key, value := range fields {
			values.Set(key, fmt.Sprint(value))
		}
		bodyReader = strings.NewReader(values.Encode())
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
			maxRetries = 4
		}

		if d, ok := node.Parameters["retryDelayMs"].(float64); ok && d > 0 {
			retryDelay = time.Duration(d) * time.Millisecond
		}
	}

	client := &http.Client{
		Timeout: time.Duration(nodeutil.ToInt(node.Parameters["timeoutMs"], 30000)) * time.Millisecond,
	}

	var lastErr error
	var resp *http.Response

	for attempt := 1; attempt <= maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return model.Item{}, ctx.Err()
		default:
		}

		var reqBody io.Reader
		if bodyReader != nil {
			if seeker, ok := bodyReader.(io.Seeker); ok {
				_, _ = seeker.Seek(0, io.SeekStart)
			}
			reqBody = bodyReader
		}

		req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
		if err != nil {
			return model.Item{}, fmt.Errorf("Httprequest operation failed: %w", err)
		}

		req.Header.Set("User-Agent", "Deskmation/1.0")
		if multipartContentType != "" {
			req.Header.Set("Content-Type", multipartContentType)
		} else if method == "POST" || method == "PUT" || method == "PATCH" {
			contentType := "application/json"
			if bodyType == "form" {
				contentType = "application/x-www-form-urlencoded"
			}
			if bodyType == "raw" {
				contentType, _ = node.Parameters["contentType"].(string)
				if contentType == "" {
					contentType = "text/plain"
				}
			}
			req.Header.Set("Content-Type", contentType)
		}

		// 1. Query Parameters từ FixedCollection
		if qList, ok := node.Parameters["queryParameters"].([]interface{}); ok && len(qList) > 0 {
			q := req.URL.Query()
			for _, itemRaw := range qList {
				if itemMap, ok := itemRaw.(map[string]interface{}); ok {
					name, _ := itemMap["name"].(string)
					val, _ := itemMap["value"].(string)
					if name != "" {
						evalVal, err := expr.EvaluateString(val, currentItem, allItems, execCtx)
						if err != nil {
							return model.Item{}, err
						}
						val = evalVal
						q.Add(name, val)
					}
				}
			}
			req.URL.RawQuery = q.Encode()
		}

		// 2. Headers từ FixedCollection
		if hList, ok := node.Parameters["headerParameters"].([]interface{}); ok && len(hList) > 0 {
			for _, itemRaw := range hList {
				if itemMap, ok := itemRaw.(map[string]interface{}); ok {
					name, _ := itemMap["name"].(string)
					val, _ := itemMap["value"].(string)
					if name != "" {
						evalVal, err := expr.EvaluateString(val, currentItem, allItems, execCtx)
						if err != nil {
							return model.Item{}, err
						}
						val = evalVal
						req.Header.Set(name, val)
					}
				}
			}
		}

		// 3. Headers từ JSON Text (fallback)
		if headersRaw, ok := node.Parameters["headers"].(string); ok && headersRaw != "" {
			evalH, err := expr.EvaluateString(headersRaw, currentItem, allItems, execCtx)
			if err != nil {
				return model.Item{}, err
			}
			headersRaw = evalH
			var customHeaders map[string]string
			if err := json.Unmarshal([]byte(headersRaw), &customHeaders); err == nil {
				for k, v := range customHeaders {
					req.Header.Set(k, v)
				}
			}
		}

		n.injectCredentials(execCtx, node, req)

		resp, err = client.Do(req)
		if err == nil && resp.StatusCode < 500 {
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
			if execCtx != nil {
				execCtx.AppendNodeLog(node.ID, fmt.Sprintf("Request %d failed (%v). Retry after %v...", attempt, lastErr, retryDelay))
			}
			select {
			case <-time.After(retryDelay):
			case <-ctx.Done():
				return model.Item{}, ctx.Err()
			}
		}
	}

	if lastErr != nil {
		return model.Item{}, fmt.Errorf("HTTP request to %s failed: %w", url, lastErr)
	}
	defer resp.Body.Close()

	responseFormat, _ := node.Parameters["responseFormat"].(string)
	if responseFormat == "file" {
		fileName := ""
		if cd := resp.Header.Get("Content-Disposition"); cd != "" {
			if _, params, err := mime.ParseMediaType(cd); err == nil {
				if fn, ok := params["filename"]; ok && fn != "" {
					fileName = fn
				}
			}
		}
		if fileName == "" {
			fileName = filepath.Base(resp.Request.URL.Path)
			if fileName == "" || fileName == "/" || fileName == "." {
				fileName = fmt.Sprintf("download_%d.bin", time.Now().Unix())
			}
		}

		fileName = filepath.Base(fileName)
		tempDir := model.GetBinaryTempDir()
		savedPath := filepath.Join(tempDir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), fileName))
		destFile, err := os.Create(savedPath)
		if err != nil {
			return model.Item{}, fmt.Errorf("Httprequest operation failed: %w", err)
		}

		written, err := io.Copy(destFile, resp.Body)
		_ = destFile.Close()
		if err != nil {
			return model.Item{}, fmt.Errorf("Httprequest operation failed: %w", err)
		}

		mimeType := resp.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		outputBinaryField, _ := node.Parameters["outputBinaryField"].(string)
		if outputBinaryField == "" {
			outputBinaryField = "data"
		}
		return model.Item{
			JSON: map[string]interface{}{
				"statusCode": resp.StatusCode,
				"headers":    resp.Header,
				"fileName":   fileName,
				"mimeType":   mimeType,
				"fileSize":   written,
				"filePath":   savedPath,
			},
			Binary: map[string]model.BinaryData{
				outputBinaryField: {
					FileName: fileName,
					MimeType: mimeType,
					FilePath: savedPath,
					FileSize: written, Temporary: true,
				},
			},
		}, nil
	}

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, (32<<20)+1))
	if len(respBytes) > 32<<20 {
		return model.Item{}, fmt.Errorf("Response exceeds the 32 MiB JSON limit. Use file output for large responses")
	}
	if err != nil {
		return model.Item{}, fmt.Errorf("Httprequest operation failed: %w", err)
	}

	var jsonBody interface{}
	if err := json.Unmarshal(respBytes, &jsonBody); err != nil || responseFormat == "text" {
		jsonBody = string(respBytes)
	}

	if fail, _ := node.Parameters["errorOnStatus"].(bool); fail && resp.StatusCode >= 400 {
		return model.Item{}, fmt.Errorf("HTTP request returned status %d", resp.StatusCode)
	}
	return model.Item{
		JSON: map[string]interface{}{
			"statusCode": resp.StatusCode,
			"headers":    resp.Header,
			"data":       jsonBody,
		},
	}, nil
}

// injectCredentials tiêm token/header/basic auth vào request
func (n *HTTPRequestNode) injectCredentials(execCtx *model.ExecutionContext, node *model.Node, req *http.Request) {
	if node.Credentials == nil || execCtx == nil {
		return
	}

	if credID, ok := node.Credentials["httpBearerAuth"]; ok && credID != "" {
		if credData := execCtx.GetCredential(credID); credData != nil {
			if token, ok := credData["token"].(string); ok && token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}
	}

	if credID, ok := node.Credentials["httpHeaderAuth"]; ok && credID != "" {
		if credData := execCtx.GetCredential(credID); credData != nil {
			headerName, _ := credData["name"].(string)
			headerValue, _ := credData["value"].(string)
			if headerName != "" && headerValue != "" {
				req.Header.Set(headerName, headerValue)
			}
		}
	}

	if credID, ok := node.Credentials["httpBasicAuth"]; ok && credID != "" {
		if credData := execCtx.GetCredential(credID); credData != nil {
			user, _ := credData["user"].(string)
			pass, _ := credData["password"].(string)
			if user != "" || pass != "" {
				req.SetBasicAuth(user, pass)
			}
		}
	}
}

func unpackItems(arr []interface{}) []model.Item {
	items := make([]model.Item, len(arr))
	for i, rawIt := range arr {
		if m, ok := rawIt.(map[string]interface{}); ok {
			items[i] = model.Item{JSON: m}
		} else {
			items[i] = model.Item{JSON: map[string]interface{}{"value": rawIt}}
		}
	}
	return items
}

// executePaginated tự động lặp theo các trang dữ liệu (Pagination Loop) và gom mảng kết quả
func (n *HTTPRequestNode) executePaginated(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, currentItem model.Item, allItems []model.Item) ([][]model.Item, error) {
	maxPages := 5
	if m, ok := node.Parameters["maxPages"].(float64); ok && m > 0 && m <= 50 {
		maxPages = int(m)
	} else if m, ok := node.Parameters["maxPages"].(int); ok && m > 0 && m <= 50 {
		maxPages = m
	}

	nextUrlPath, _ := node.Parameters["nextUrlPath"].(string)
	if nextUrlPath == "" {
		nextUrlPath = "data.next_page_url"
	}

	var aggregatedItems []model.Item
	nodeCopy := *node
	nodeCopy.Parameters = make(map[string]interface{})
	for k, v := range node.Parameters {
		nodeCopy.Parameters[k] = v
	}

	for page := 1; page <= maxPages; page++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		resItem, err := n.executeSingle(ctx, execCtx, &nodeCopy, currentItem, allItems)
		if err != nil {
			return [][]model.Item{aggregatedItems}, err
		}

		// Trích xuất items từ data nếu là mảng
		if path, _ := node.Parameters["itemsPath"].(string); path != "" {
			items, err := responseItems(resItem, node)
			if err != nil {
				return [][]model.Item{aggregatedItems}, err
			}
			aggregatedItems = append(aggregatedItems, items...)
		} else if dataArray, ok := resItem.JSON["data"].([]interface{}); ok {
			aggregatedItems = append(aggregatedItems, unpackItems(dataArray)...)
		} else if dataMap, ok := resItem.JSON["data"].(map[string]interface{}); ok {
			foundArray := false
			for _, field := range []string{"items", "results", "data"} {
				if arr, ok := dataMap[field].([]interface{}); ok {
					foundArray = true
					aggregatedItems = append(aggregatedItems, unpackItems(arr)...)
					break
				}
			}
			if !foundArray {
				aggregatedItems = append(aggregatedItems, resItem)
			}
		} else {
			aggregatedItems = append(aggregatedItems, resItem)
		}

		// Tìm URL trang tiếp theo
		nextVal := expr.ExtractField(resItem.JSON, nextUrlPath)
		nextURL, _ := nextVal.(string)
		if nextURL == "" || nextURL == fmt.Sprintf("%v", nodeCopy.Parameters["url"]) {
			break
		}

		nodeCopy.Parameters["url"] = nextURL
		time.Sleep(20 * time.Millisecond)
	}

	return [][]model.Item{aggregatedItems}, nil
}

func responseItems(item model.Item, current *model.Node) ([]model.Item, error) {
	path, _ := current.Parameters["itemsPath"].(string)
	if path == "" {
		return []model.Item{item}, nil
	}
	values, ok := expr.ExtractField(item.JSON, path).([]interface{})
	if !ok {
		return nil, fmt.Errorf("Response item field %q must contain an array", path)
	}
	return unpackItems(values), nil
}
