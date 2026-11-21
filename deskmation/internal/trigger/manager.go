package trigger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"deskmation/internal/execution"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"deskmation/internal/nodes/scheduletrigger"
	"deskmation/internal/storage"
	"github.com/fsnotify/fsnotify"
	"github.com/robfig/cron/v3"
)

// Manager quản lý các trigger nền: Webhook HTTP Server và Cron Schedule
type Manager struct {
	execution   *execution.Service
	storage     *storage.Storage
	webhooks    *WebhookServer
	cron        *cron.Cron
	cronEntries map[string]cron.EntryID
	watchers    map[string]context.CancelFunc
	notifier    func(title, msg string)
	mu          sync.Mutex
	ctx         context.Context
	cancel      context.CancelFunc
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
	} else if res != nil && res.Status == "waiting" {
		notifier(fmt.Sprintf("%s: %s paused", prefix, wfName), "The execution will continue when its resume condition is met")
	} else if res != nil && res.Status == "success" && res.Error != "" {
		notifier(fmt.Sprintf("%s: %s history not saved", prefix, wfName), res.Error)
	} else if res != nil && res.Error != "" {
		notifier(fmt.Sprintf("%s: %s failed", prefix, wfName), res.Error)
	} else {
		notifier(fmt.Sprintf("%s: %s completed", prefix, wfName), successMsg)
	}
}

// NewManager khởi tạo TriggerManager với cổng webhook và engine
func NewManager(service *execution.Service, store *storage.Storage, webhookAddr string) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	manager := &Manager{
		ctx: ctx, cancel: cancel,
		execution:   service,
		storage:     store,
		cron:        cron.New(),
		cronEntries: make(map[string]cron.EntryID),
		watchers:    make(map[string]context.CancelFunc),
	}
	manager.webhooks = newWebhookServer(service, store, webhookAddr, manager.notify)
	if service != nil {
		service.SetCompletionNotifier(manager.CompleteExecution)
	}
	return manager

}

func (m *Manager) Start(ctx context.Context) error {
	if err := m.webhooks.Start(); err != nil {
		return err
	}
	m.cron.Start()
	m.ReloadWorkflows()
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
	runner := m.cron
	m.mu.Unlock()
	if runner != nil {
		runner.Stop()
	}
	if m.webhooks != nil {
		return m.webhooks.Stop(ctx)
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

	workflows, err := m.storage.ListPublishedWorkflows()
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
					res, err := m.execution.RunTriggered(m.ctx, targetWf, triggerID, []model.Item{item})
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
				result, err := m.execution.RunTriggered(ctx, wf, triggerID, items)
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
		return m.webhooks.Listen(ctx, *selected)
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
