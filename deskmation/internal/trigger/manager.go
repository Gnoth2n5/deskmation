package trigger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"deskmation/internal/core"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes/scheduletrigger"
	"deskmation/internal/storage"
	"github.com/fsnotify/fsnotify"
	"github.com/robfig/cron/v3"
)

// Manager quản lý các trigger nền: Webhook HTTP Server và Cron Schedule
type Manager struct {
	engine      *core.Engine
	storage     *storage.Storage
	webhookAddr string
	server      *http.Server
	cron        *cron.Cron
	cronEntries map[string]cron.EntryID
	watchers    map[string]context.CancelFunc
	notifier    func(title, msg string)
	mu          sync.Mutex
	ctx         context.Context
	cancel      context.CancelFunc
	listeners   map[string]testListener
}

type testListener struct {
	method string
	items  chan []model.Item
	ctx    context.Context
	node   model.Node
}

// SetNotifier cài đặt callback phát thông báo desktop khi trigger kích hoạt
func (m *Manager) SetNotifier(fn func(title, msg string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.notifier = fn
}

func (m *Manager) notify(prefix, wfName string, err error, res *model.ExecutionResult, successMsg string) {
	m.mu.Lock()
	notifier := m.notifier
	m.mu.Unlock()
	if notifier == nil {
		return
	}
	if err != nil {
		notifier(fmt.Sprintf("%s: %s failed", prefix, wfName), err.Error())
	} else if res != nil && res.Status == "success" && res.Error != "" {
		notifier(fmt.Sprintf("%s: %s history not saved", prefix, wfName), res.Error)
	} else if res != nil && res.Error != "" {
		notifier(fmt.Sprintf("%s: %s failed", prefix, wfName), res.Error)
	} else {
		notifier(fmt.Sprintf("%s: %s completed", prefix, wfName), successMsg)
	}
}

func (m *Manager) saveExecution(result *model.ExecutionResult) {
	if result == nil || m.storage == nil {
		return
	}
	if err := m.storage.SaveExecution(result); err != nil {
		result.Error = strings.TrimSpace(result.Error + " Execution history could not be saved: " + err.Error())
	}
}

func (m *Manager) runTriggeredWorkflow(ctx context.Context, wf *model.Workflow, triggerID string, items []model.Item) (*model.ExecutionResult, error) {
	result, err := m.engine.Run(ctx, wf, core.RunOptions{TriggerID: triggerID, TriggerData: items})
	m.saveExecution(result)
	if result != nil && result.Status == "error" && ctx.Err() == nil {
		errorResult, errorErr := m.engine.RunErrorWorkflow(ctx, wf, result)
		m.saveExecution(errorResult)
		if errorErr != nil {
			result.Error += " Error workflow could not run: " + errorErr.Error()
		}
		if errorResult != nil && errorResult.Status == "error" {
			result.Error += " Error workflow failed: " + errorResult.Error
		}
	}
	return result, err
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

// NewManager khởi tạo TriggerManager với cổng webhook và engine
func NewManager(engine *core.Engine, store *storage.Storage, webhookAddr string) *Manager {
	if engine != nil && store != nil {
		engine.SetWorkflowStore(store)
		engine.SetCredentialResolver(store)
	}
	if webhookAddr == "" {
		webhookAddr = "127.0.0.1:5679"
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		ctx: ctx, cancel: cancel, listeners: map[string]testListener{},
		engine:      engine,
		storage:     store,
		webhookAddr: webhookAddr,
		cron:        cron.New(),
		cronEntries: make(map[string]cron.EntryID),
		watchers:    make(map[string]context.CancelFunc),
	}
}

// Start kích hoạt HTTP server và cron runner
func (m *Manager) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook/", m.handleWebhook(false))
	mux.HandleFunc("/webhook-test/", m.handleWebhook(true))

	m.server = &http.Server{
		Addr:              m.webhookAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", m.webhookAddr)
	if err != nil {
		return err
	}
	m.server.Addr = listener.Addr().String()
	m.cron.Start()
	m.ReloadWorkflows()

	go func() {
		fmt.Printf("[Deskmation] Webhook server listening at http://%s\n", m.server.Addr)
		if err := m.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Printf("[Deskmation] Webhook server failed: %v\n", err)
		}
	}()

	return nil
}

// Stop dừng Webhook Server và Cron Runner
func (m *Manager) Stop(ctx context.Context) error {
	m.mu.Lock()
	m.cancel()
	for _, cancel := range m.watchers {
		cancel()
	}
	clear(m.watchers)
	server := m.server
	runner := m.cron
	m.mu.Unlock()
	if runner != nil {
		runner.Stop()
	}
	if server != nil {
		return server.Shutdown(ctx)
	}
	return nil
}

// ReloadWorkflows đồng bộ lại các cron jobs và webhook paths từ SQLite
func (m *Manager) ReloadWorkflows() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.storage == nil {
		return
	}

	workflows, err := m.storage.ListWorkflows()
	if err != nil {
		return
	}

	// 1. Reset các cron jobs và file watchers cũ
	for _, entryID := range m.cronEntries {
		m.cron.Remove(entryID)
	}
	clear(m.cronEntries)

	for _, cancel := range m.watchers {
		cancel()
	}
	clear(m.watchers)

	// 2. Đăng ký lại các workflow active có ScheduleTrigger hoặc LocalFileTrigger
	for _, wf := range workflows {
		if !wf.Active {
			continue
		}

		for _, node := range wf.Nodes {
			if node.Disabled {
				continue
			}
			if node.Type == "deskmation.emailTrigger" {
				watchCtx, cancel := context.WithCancel(m.ctx)
				m.watchers[fmt.Sprintf("mail:%q:%q", wf.ID, node.ID)] = cancel
				go m.runEmailWatcher(watchCtx, wf, node, nil)
			}

			if node.Type == "deskmation.scheduleTrigger" {
				rule, _ := node.Parameters["rule"].(string)
				schedule, cronExpr, err := scheduletrigger.ParseSchedule(node, wf.Settings)
				if err != nil {
					// Report after ReloadWorkflows releases the manager lock.
					go m.notify("Schedule", wf.Name, err, nil, "")
					continue
				}

				targetWf := wf
				triggerID := node.ID
				entryID := m.cron.Schedule(schedule, cron.FuncJob(func() {
					now := time.Now()
					item := model.Item{
						JSON: map[string]interface{}{
							"timestamp":      now.Format(time.RFC3339),
							"rule":           rule,
							"cronExpression": cronExpr,
							"unix":           now.Unix(),
						},
					}
					res, err := m.runTriggeredWorkflow(m.ctx, targetWf, triggerID, []model.Item{item})
					m.notify("Cron", targetWf.Name, err, res, "Scheduled execution completed")
				}))
				m.cronEntries[wf.ID+":"+node.ID] = entryID
			}

			if node.Type == "deskmation.localFileTrigger" {
				folderPath, _ := node.Parameters["folderPath"].(string)
				if folderPath == "" {
					continue
				}
				eventsStr, _ := node.Parameters["events"].(string)
				if eventsStr == "" {
					eventsStr = "create,write"
				}
				fileFilter, _ := node.Parameters["fileFilter"].(string)
				fileFilter = strings.TrimSpace(fileFilter)

				debounceMs := 500
				if d, ok := node.Parameters["debounceMs"].(float64); ok && d > 0 {
					debounceMs = int(d)
				} else if d, ok := node.Parameters["debounceMs"].(int); ok && d > 0 {
					debounceMs = d
				}

				watcher, err := fsnotify.NewWatcher()
				if err != nil {
					continue
				}
				if err := watchFolders(watcher, folderPath, folderPath, node.Parameters); err != nil {
					_ = watcher.Close()
					continue
				}

				watchCtx, cancel := context.WithCancel(m.ctx)
				m.watchers[wf.ID+":"+node.ID] = cancel

				targetWf := wf
				go m.runFileWatcher(watchCtx, watcher, targetWf, node.ID, folderPath, eventsStr, fileFilter, debounceMs, nil)
			}
		}
	}
}

func (m *Manager) runFileWatcher(ctx context.Context, watcher *fsnotify.Watcher, wf *model.Workflow, triggerID, folderPath, eventsStr, fileFilter string, debounceMs int, onEvent func([]model.Item)) {
	defer watcher.Close()
	parameters := watchParameters(wf, triggerID)
	patterns, _ := parameters["ignorePatterns"].(string)
	type pendingEvent struct {
		event fsnotify.Event
		due   time.Time
	}
	pending := map[string]pendingEvent{}
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	var timerChannel <-chan time.Time
	arm := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timerChannel = nil
		var due time.Time
		for _, event := range pending {
			if due.IsZero() || event.due.Before(due) {
				due = event.due
			}
		}
		if !due.IsZero() {
			timer.Reset(max(0, time.Until(due)))
			timerChannel = timer.C
		}
	}
	eventName := func(event fsnotify.Event) string {
		switch {
		case event.Has(fsnotify.Remove):
			return "remove"
		case event.Has(fsnotify.Rename):
			return "rename"
		case event.Has(fsnotify.Create):
			return "create"
		case event.Has(fsnotify.Write):
			return "write"
		}
		return ""
	}
	for {
		select {
		case <-ctx.Done():
			return
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			m.notify("File watcher", wf.Name, err, nil, "")
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			ignored, err := ignoredPath(event.Name, folderPath, patterns)
			if err != nil {
				m.notify("File watcher", wf.Name, err, nil, "")
				continue
			}
			if ignored {
				continue
			}
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					if err := watchFolders(watcher, folderPath, event.Name, parameters); err != nil {
						m.notify("File watcher", wf.Name, err, nil, "")
					}
				}
			}
			name := eventName(event)
			if name == "" {
				continue
			}
			if fileFilter != "" && fileFilter != "*" && fileFilter != "*.*" {
				match, err := filepath.Match(fileFilter, filepath.Base(event.Name))
				if err != nil || !match {
					continue
				}
			}
			if !strings.Contains(strings.ToLower(eventsStr), name) {
				if prior, exists := pending[event.Name]; exists {
					prior.due = time.Now().Add(time.Duration(debounceMs) * time.Millisecond)
					pending[event.Name] = prior
					arm()
				}
				continue
			}
			pending[event.Name] = pendingEvent{event: event, due: time.Now().Add(time.Duration(debounceMs) * time.Millisecond)}
			arm()
		case now := <-timerChannel:
			paths := []string{}
			for path, event := range pending {
				if !event.due.After(now) {
					paths = append(paths, path)
				}
			}
			sort.Strings(paths)
			for _, path := range paths {
				event := pending[path].event
				delete(pending, path)
				var size int64
				if info, err := os.Stat(path); err == nil {
					size = info.Size()
				}
				items := []model.Item{{JSON: map[string]interface{}{"event": eventName(event), "filePath": path, "fileName": filepath.Base(path), "fileExtension": filepath.Ext(path), "fileSize": size, "timestamp": time.Now().Format(time.RFC3339)}}}
				if onEvent != nil {
					onEvent(items)
					continue
				}
				result, err := m.runTriggeredWorkflow(ctx, wf, triggerID, items)
				m.notify("File watcher", wf.Name, err, result, "File event processed")
			}
			arm()
		}
	}
}

func (m *Manager) Listen(ctx context.Context, wf *model.Workflow, nodeID string) ([]model.Item, error) {
	if wf == nil {
		return nil, fmt.Errorf("Workflow is required")
	}
	var selected *model.Node
	for i := range wf.Nodes {
		if wf.Nodes[i].ID == nodeID {
			selected = &wf.Nodes[i]
			break
		}
	}
	if selected == nil || selected.Disabled {
		return nil, fmt.Errorf("The selected trigger does not exist")
	}
	items := make(chan []model.Item, 1)
	switch selected.Type {
	case "deskmation.emailTrigger":
		watchCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		go m.runEmailWatcher(watchCtx, wf, *selected, func(data []model.Item) {
			select {
			case items <- data:
			default:
			}
		})
	case "deskmation.webhookTrigger":
		path, _ := selected.Parameters["path"].(string)
		path = strings.Trim(path, "/")
		if path == "" {
			return nil, fmt.Errorf("Webhook path is required")
		}
		method, _ := selected.Parameters["httpMethod"].(string)
		if method == "" {
			method = "POST"
		}
		m.mu.Lock()
		if _, exists := m.listeners[path]; exists {
			m.mu.Unlock()
			return nil, fmt.Errorf("A test listener already uses this path")
		}
		m.listeners[path] = testListener{method: method, items: items, ctx: ctx, node: *selected}
		m.mu.Unlock()
		defer func() { m.mu.Lock(); delete(m.listeners, path); m.mu.Unlock() }()
	case "deskmation.localFileTrigger":
		folder, _ := selected.Parameters["folderPath"].(string)
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return nil, err
		}
		if err := watchFolders(watcher, folder, folder, selected.Parameters); err != nil {
			watcher.Close()
			return nil, err
		}
		watchCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		events, _ := selected.Parameters["events"].(string)
		if events == "" {
			events = "create,write"
		}
		filter, _ := selected.Parameters["fileFilter"].(string)
		debounce := node.ToInt(selected.Parameters["debounceMs"], 500)
		go m.runFileWatcher(watchCtx, watcher, wf, nodeID, folder, events, filter, debounce, func(data []model.Item) {
			select {
			case items <- data:
			default:
			}
		})
	default:
		return nil, fmt.Errorf("This node does not support event listening")
	}
	select {
	case data := <-items:
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// ruleToCron chuyển đổi rule định kỳ nhanh sang chuẩn cron 5-field
func ruleToCron(rule string) string {
	switch rule {
	case "everyMinute":
		return "* * * * *"
	case "every5Minutes":
		return "*/5 * * * *"
	case "everyHour":
		return "0 * * * *"
	case "everyDay":
		return "0 0 * * *"
	case "everyWeek":
		return "0 0 * * 0"
	default:
		return rule
	}
}

// handleWebhook xử lý request gửi tới /webhook/:path hoặc /webhook-test/:path
func (m *Manager) handleWebhook(isTest bool) http.HandlerFunc {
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

		// Đọc Body
		bodyBytes, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
		if readErr != nil {
			http.Error(w, "Request body could not be read", http.StatusRequestEntityTooLarge)
			return
		}
		defer r.Body.Close()

		var bodyData interface{}
		if len(bodyBytes) > 0 {
			if err := json.Unmarshal(bodyBytes, &bodyData); err != nil {
				bodyData = string(bodyBytes)
			}
		} else {
			bodyData = map[string]interface{}{}
		}

		headers := flatten(r.Header)
		query := flatten(r.URL.Query())
		if isTest {
			m.mu.Lock()
			listener, exists := m.listeners[targetPath]
			m.mu.Unlock()
			if !exists || listener.ctx.Err() != nil {
				http.Error(w, "Start a test listener in the node editor", http.StatusNotFound)
				return
			}
			if listener.method != "ANY" && listener.method != r.Method {
				http.Error(w, "HTTP method does not match the trigger", http.StatusMethodNotAllowed)
				return
			}
			if !m.authenticateWebhook(w, r, listener.node) {
				return
			}
			item := model.Item{JSON: map[string]interface{}{"headers": headers, "query": query, "body": webhookBody(listener.node, bodyBytes, bodyData), "method": r.Method, "path": r.URL.Path, "timestamp": time.Now().Format(time.RFC3339)}}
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
		if m.storage == nil {
			http.Error(w, `{"error": "Storage is unavailable"}`, http.StatusInternalServerError)
			return
		}

		workflows, err := m.storage.ListWorkflows()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}

		var targetWorkflow *model.Workflow
		var triggerNode model.Node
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

					pathMatch := (nodePath == targetPath || wf.ID == targetPath)
					methodMatch := (nodeMethod == r.Method || nodeMethod == "ANY")

					if pathMatch && methodMatch {
						targetWorkflow = wf
						triggerNode = node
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

		if !m.authenticateWebhook(w, r, triggerNode) {
			return
		}

		// Capture the accepted request.
		triggerItem := model.Item{
			JSON: map[string]interface{}{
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

		result, err := m.runTriggeredWorkflow(runCtx, targetWorkflow, triggerNode.ID, []model.Item{triggerItem})
		m.notify("Webhook", targetWorkflow.Name, err, result, fmt.Sprintf("Received request %s %s", r.Method, r.URL.Path))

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
		if value, ok := triggerNode.Parameters["responseCode"]; ok {
			code = node.ToInt(value, 200)
		}
		if code < 200 || code > 599 {
			code = 200
		}
		mode, _ := triggerNode.Parameters["responseMode"].(string)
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
			body, err := node.ResolveJSON(triggerNode.Parameters["responseBody"], items[0], items, execution)
			if err != nil {
				http.Error(w, "Response body could not be evaluated", 500)
				return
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
			w.WriteHeader(code)
			if r.Method != "HEAD" && code != 204 && code != 304 {
				_ = json.NewEncoder(w).Encode(body)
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
