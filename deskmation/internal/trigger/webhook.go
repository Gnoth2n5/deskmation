package trigger

import (
	"context"
	"crypto/subtle"
	"deskmation/internal/execution"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/storage"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type WebhookServer struct {
	storage     *storage.Storage
	execution   *execution.Service
	webhookAddr string
	server      *http.Server
	mu          sync.Mutex
	listeners   map[string]testListener
	notify      func(string, string, error, *model.ExecutionResult, string)
}
type testListener struct {
	method string
	items  chan []model.Item
	ctx    context.Context
	node   model.Node
}

func newWebhookServer(service *execution.Service, store *storage.Storage, address string, notify func(string, string, error, *model.ExecutionResult, string)) *WebhookServer {
	if address == "" {
		address = "127.0.0.1:5679"
	}
	return &WebhookServer{storage: store, execution: service, webhookAddr: address, listeners: map[string]testListener{}, notify: notify}
}
func (h *WebhookServer) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook/", h.handleWebhook(false))
	mux.HandleFunc("/webhook-test/", h.handleWebhook(true))
	mux.HandleFunc("/resume/", h.handleResume)
	mux.HandleFunc("/form/", h.handleForm)

	h.server = &http.Server{
		Addr:              h.webhookAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", h.webhookAddr)
	if err != nil {
		return err
	}
	h.server.Addr = listener.Addr().String()
	host, port, err := net.SplitHostPort(h.server.Addr)
	if err != nil {
		listener.Close()
		return err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	h.execution.SetResumeBaseURL("http://" + net.JoinHostPort(host, port))

	go func() {
		fmt.Printf("[Deskmation] Webhook server listening at http://%s\n", h.server.Addr)
		if err := h.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Printf("[Deskmation] Webhook server failed: %v\n", err)
		}
	}()

	return nil
}

func (h *WebhookServer) Stop(ctx context.Context) error {
	if h.server != nil {
		return h.server.Shutdown(ctx)
	}
	return nil
}
func (h *WebhookServer) Listen(ctx context.Context, current model.Node) ([]model.Item, error) {
	path, _ := current.Parameters["path"].(string)
	path = strings.Trim(path, "/")
	if path == "" {
		return nil, fmt.Errorf("Webhook path is required")
	}
	method, _ := current.Parameters["httpMethod"].(string)
	if method == "" {
		method = "POST"
	}
	items := make(chan []model.Item, 1)
	h.mu.Lock()
	if _, exists := h.listeners[path]; exists {
		h.mu.Unlock()
		return nil, fmt.Errorf("A test listener already uses this path")
	}
	h.listeners[path] = testListener{method: method, items: items, ctx: ctx, node: current}
	h.mu.Unlock()
	defer func() { h.mu.Lock(); delete(h.listeners, path); h.mu.Unlock() }()
	select {
	case data := <-items:
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func flatten(values map[string][]string) map[string]interface{} {
	res := make(map[string]interface{}, len(values))
	for k, v := range values {
		if len(v) == 1 {
			res[k] = v[0]
		} else {
			res[k] = v
		}
	}
	return res
}

// handleWebhook xử lý request gửi tới /webhook/:path hoặc /webhook-test/:path
func (h *WebhookServer) handleWebhook(isTest bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		prefix := "/webhook/"
		if isTest {
			prefix = "/webhook-test/"
		}
		targetPath := strings.TrimPrefix(r.URL.Path, prefix)
		targetPath = strings.Trim(targetPath, "/")

		if targetPath == "" {
			http.Error(w, `{"error": "Webhook path is required"}`, http.StatusBadRequest)
			return
		}

		var bodyData interface{}
		var binary map[string]model.BinaryData
		var bodyBytes []byte
		parse := func() bool {
			var readErr error
			bodyData, binary, readErr = parseRequest(r, w)
			if readErr != nil {
				http.Error(w, "Request body could not be read", 413)
				return false
			}
			bodyBytes, _ = r.Context().Value(requestRawKey{}).([]byte)
			if bodyBytes == nil {
				bodyBytes, _ = json.Marshal(bodyData)
			}
			return true
		}

		headers := flatten(r.Header)
		query := flatten(r.URL.Query())
		if isTest {
			h.mu.Lock()
			listener, exists := h.listeners[targetPath]
			h.mu.Unlock()
			if !exists || listener.ctx.Err() != nil {
				http.Error(w, "Start a test listener in the node editor", http.StatusNotFound)
				return
			}
			if listener.method != "ANY" && listener.method != r.Method {
				http.Error(w, "HTTP method does not match the trigger", http.StatusMethodNotAllowed)
				return
			}
			if !h.authenticateWebhook(w, r, listener.node) {
				return
			}
			if !parse() {
				return
			}
			item := model.Item{Binary: binary, JSON: map[string]interface{}{"headers": headers, "query": query, "body": webhookBody(listener.node, bodyBytes, bodyData), "method": r.Method, "path": r.URL.Path, "timestamp": time.Now().Format(time.RFC3339)}}
			select {
			case listener.items <- []model.Item{item}:
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"status":"received"}`))
			default:
				http.Error(w, "The test event was already received", http.StatusConflict)
			}
			return
		}

		// Tìm workflow khớp với webhook path
		if h.storage == nil {
			http.Error(w, `{"error": "Storage is unavailable"}`, http.StatusInternalServerError)
			return
		}

		workflows, err := h.storage.ListPublishedWorkflows()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}

		var targetWorkflow *model.Workflow
		var triggerNode model.Node
		routeParams := map[string]interface{}{}
		for _, wf := range workflows {
			if !isTest && !wf.Active {
				continue
			}

			for _, node := range wf.Nodes {
				if node.Type == "deskmation.webhookTrigger" && !node.Disabled {
					nodePath, _ := node.Parameters["path"].(string)
					nodePath = strings.Trim(nodePath, "/")
					nodeMethod, _ := node.Parameters["httpMethod"].(string)
					if nodeMethod == "" {
						nodeMethod = "GET"
					}

					captured, pathMatch := matchRoute(nodePath, targetPath)
					pathMatch = pathMatch || wf.ID == targetPath
					methodMatch := (nodeMethod == r.Method || nodeMethod == "ANY")

					if pathMatch && methodMatch {
						targetWorkflow = wf
						triggerNode = node
						routeParams = captured
						break
					}
				}
			}
			if targetWorkflow != nil {
				break
			}
		}

		if targetWorkflow == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"error":  fmt.Sprintf("No workflow listens at '%s' with method %s", targetPath, r.Method),
				"status": "not_found",
				"isTest": isTest,
			})
			return
		}

		if !h.authenticateWebhook(w, r, triggerNode) {
			return
		}

		if !parse() {
			return
		}
		// Capture the accepted request.
		triggerItem := model.Item{
			Binary: binary,
			JSON: map[string]interface{}{
				"params":    routeParams,
				"headers":   headers,
				"query":     query,
				"body":      webhookBody(triggerNode, bodyBytes, bodyData),
				"method":    r.Method,
				"path":      r.URL.Path,
				"timestamp": time.Now().Format(time.RFC3339),
			},
		}

		runCtx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()

		responded := false
		respond := func(reply model.WebhookReply) error {
			configured, _ := triggerNode.Parameters["responseMode"].(string)
			if configured != "node" {
				return fmt.Errorf("Set the webhook response mode to Respond to Webhook node")
			}
			if responded {
				return fmt.Errorf("The webhook already has a response")
			}
			if err := sendReply(w, r, reply); err != nil {
				return err
			}
			responded = true
			return nil
		}
		result, err := h.execution.RunWebhook(runCtx, targetWorkflow, triggerNode.ID, []model.Item{triggerItem}, respond)
		h.notify("Webhook", targetWorkflow.Name, err, result, fmt.Sprintf("Received request %s %s", r.Method, r.URL.Path))

		if responded {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err != nil || result == nil || result.Status == "error" || result.Status == "cancelled" {
			if err == nil {
				if result == nil {
					err = fmt.Errorf("Execution did not return a result")
				} else {
					err = fmt.Errorf("%s", result.Error)
				}
			}
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "error",
				"error":  err.Error(),
			})
			return
		}

		code := 200
		if result.Status == "waiting" {
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "waiting", "executionId": result.ExecutionID})
			return
		}
		if value, ok := triggerNode.Parameters["responseCode"]; ok {
			code = node.ToInt(value, 200)
		}
		if code < 200 || code > 599 {
			code = 200
		}
		mode, _ := triggerNode.Parameters["responseMode"].(string)
		if mode == "node" {
			http.Error(w, "Connect Respond to Webhook to send a response", 500)
			return
		}
		if mode == "custom" {
			items := []model.Item{triggerItem}
			execution := model.NewExecutionContext(targetWorkflow)
			execution.Context = runCtx
			for _, current := range targetWorkflow.Nodes {
				if value, exists := result.NodeResults[current.ID]; exists {
					execution.SetNodeOutput(current.ID, value.Data)
					if len(value.Data) > 0 && len(value.Data[0]) > 0 {
						items = value.Data[0]
					}
				}
			}
			rawHeaders, err := node.ResolveJSON(triggerNode.Parameters["responseHeaders"], items[0], items, execution)
			if err != nil {
				http.Error(w, "Response headers could not be evaluated", 500)
				return
			}
			headers, err := webhookHeaders(rawHeaders)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			for key, value := range headers {
				w.Header().Set(key, value)
			}
			kind, _ := triggerNode.Parameters["responseType"].(string)
			reply := model.WebhookReply{Mode: kind, Status: code, Headers: headers}
			if kind == "" || kind == "json" {
				reply.Body, err = node.ResolveJSON(triggerNode.Parameters["responseBody"], items[0], items, execution)
				if err != nil {
					http.Error(w, "Response body could not be evaluated. Check the JSON response.", 500)
					return
				}
			}
			if kind == "text" {
				text, _ := triggerNode.Parameters["responseText"].(string)
				reply.Body, err = expr.EvaluateString(text, items[0], items, execution)
				if err != nil {
					http.Error(w, "Response text could not be evaluated", 500)
					return
				}
			}
			if kind == "binary" {
				field, _ := triggerNode.Parameters["binaryProperty"].(string)
				if field == "" {
					field = "data"
				}
				reply.Binary = items[0].Binary[field]
			}
			if err := sendReply(w, r, reply); err != nil {
				http.Error(w, err.Error(), 500)
			}
			return
		}

		w.WriteHeader(code)
		response := map[string]interface{}{
			"status":      "success",
			"executionId": result.ExecutionID,
			"nodeResults": result.NodeResults,
		}
		if result.Error != "" {
			response["error"] = result.Error
		}
		_ = json.NewEncoder(w).Encode(response)
	}
}

func (h *WebhookServer) authenticateWebhook(w http.ResponseWriter, r *http.Request, current model.Node) bool {
	mode, _ := current.Parameters["authentication"].(string)
	if mode == "" || mode == "none" {
		return true
	}
	values := current.Parameters
	credentialType := "httpBasicAuth"
	if mode == "header" {
		credentialType = "httpHeaderAuth"
	} else if mode != "basic" {
		http.Error(w, "Select a supported authentication method", 500)
		return false
	}
	if id := current.Credentials[credentialType]; id != "" {
		if h.storage == nil {
			http.Error(w, "The credential service is unavailable", 500)
			return false
		}
		credential, err := h.storage.GetCredential(id)
		if err != nil || credential == nil || credential.Type != credentialType {
			http.Error(w, "Select a valid webhook credential", 500)
			return false
		}
		values = credential.Data
	}
	valid := false
	if mode == "basic" {
		expectedUser, _ := values["user"].(string)
		expectedPassword, _ := values["password"].(string)
		if expectedUser == "" || expectedPassword == "" {
			http.Error(w, "Configure the webhook username and password", 500)
			return false
		}
		user, password, ok := r.BasicAuth()
		valid = ok && subtle.ConstantTimeCompare([]byte(user), []byte(expectedUser)) == 1 && subtle.ConstantTimeCompare([]byte(password), []byte(expectedPassword)) == 1
		if !valid {
			w.Header().Set("WWW-Authenticate", `Basic realm="Deskmation"`)
		}
	} else {
		name, _ := values["name"].(string)
		value, _ := values["value"].(string)
		if name == "" || value == "" {
			http.Error(w, "Configure the webhook header name and value", 500)
			return false
		}
		valid = subtle.ConstantTimeCompare([]byte(r.Header.Get(name)), []byte(value)) == 1
	}
	if !valid {
		http.Error(w, "Webhook authentication failed", http.StatusUnauthorized)
	}
	return valid
}

func webhookBody(current model.Node, raw []byte, parsed interface{}) interface{} {
	if mode, _ := current.Parameters["rawBody"].(bool); mode {
		return string(raw)
	}
	return parsed
}

func webhookHeaders(value interface{}) (map[string]string, error) {
	if value == nil {
		return nil, nil
	}
	object, ok := value.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("Response headers must contain a JSON object")
	}
	headers := map[string]string{}
	for key, value := range object {
		text, ok := value.(string)
		if !ok || strings.ContainsAny(key+text, "\r\n") || key == "" {
			return nil, fmt.Errorf("Response headers must contain valid names and string values")
		}
		headers[key] = text
	}
	return headers, nil
}
