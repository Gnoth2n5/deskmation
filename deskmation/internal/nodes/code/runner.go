package code

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"github.com/dop251/goja"
)

// setupVM khởi tạo môi trường Goja với console và helper $now
func setupVM(vm *goja.Runtime, execCtx *model.ExecutionContext, nodeID string) {
	consoleObj := vm.NewObject()
	_ = consoleObj.Set("log", func(call goja.FunctionCall) goja.Value {
		var parts []string
		for _, arg := range call.Arguments {
			exportVal := arg.Export()
			if m, ok := exportVal.(map[string]interface{}); ok {
				b, _ := json.Marshal(m)
				parts = append(parts, string(b))
			} else {
				parts = append(parts, fmt.Sprintf("%v", exportVal))
			}
		}
		msg := strings.Join(parts, " ")
		if execCtx != nil {
			execCtx.AppendNodeLog(nodeID, msg)
		}
		return goja.Undefined()
	})
	for _, level := range []string{"warn", "error"} {
		lvl := level
		prefix := "[" + strings.ToUpper(lvl) + "] "
		_ = consoleObj.Set(lvl, func(call goja.FunctionCall) goja.Value {
			msg := prefix + fmt.Sprintf("%v", call.Argument(0).Export())
			if execCtx != nil {
				execCtx.AppendNodeLog(nodeID, msg)
			}
			return goja.Undefined()
		})
	}
	_ = vm.Set("console", consoleObj)

	now := time.Now()
	nowObj := vm.NewObject()
	_ = nowObj.Set("iso", now.Format(time.RFC3339))
	_ = nowObj.Set("unix", now.Unix())
	_ = nowObj.Set("unixMs", now.UnixMilli())
	_ = nowObj.Set("year", now.Year())
	_ = nowObj.Set("month", int(now.Month()))
	_ = nowObj.Set("day", now.Day())
	_ = nowObj.Set("hour", now.Hour())
	_ = nowObj.Set("minute", now.Minute())
	_ = nowObj.Set("second", now.Second())
	_ = vm.Set("$now", nowObj)
}

func normalizeItem(val interface{}, bin map[string]model.BinaryData) model.Item {
	if m, ok := val.(map[string]interface{}); ok {
		if rawBinary, exists := m["binary"]; exists {
			data, err := json.Marshal(rawBinary)
			if err == nil {
				_ = json.Unmarshal(data, &bin)
			}
		}
		links := []model.ItemLink{}
		if raw, exists := m["pairedItem"]; exists {
			if data, err := json.Marshal(raw); err == nil {
				_ = json.Unmarshal(data, &links)
			}
		}
		if innerJSON, ok := m["json"].(map[string]interface{}); ok {
			return model.Item{JSON: innerJSON, Binary: bin, PairedItem: links}
		}
		return model.Item{JSON: m, Binary: bin}
	}
	return model.Item{JSON: map[string]interface{}{"value": val}, Binary: bin}
}

// Execute khởi tạo môi trường Goja và chạy mã JavaScript
func (n *CodeNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	jsCode, _ := node.Parameters["jsCode"].(string)
	if strings.TrimSpace(jsCode) == "" {
		return [][]model.Item{inputItems}, nil
	}

	mode, _ := node.Parameters["mode"].(string)
	if mode == "" {
		mode = "all"
	}

	vm := goja.New()
	setupVM(vm, execCtx, node.ID)

	// Bảo vệ ngắt timeout 10s hoặc khi context bị hủy
	stopTimer := time.AfterFunc(10*time.Second, func() {
		vm.Interrupt("JavaScript exceeded the 10-second time limit")
	})
	defer stopTimer.Stop()

	stopCtxWatch := context.AfterFunc(ctx, func() {
		vm.Interrupt(ctx.Err())
	})
	defer stopCtxWatch()

	wrappedScript := fmt.Sprintf("(function() {\n%s\n})()", jsCode)

	first := model.Item{}
	if len(inputItems) > 0 {
		first = inputItems[0]
	}
	expr.Bind(vm, first, inputItems, execCtx)

	// Mode 1: Run Once for Each Item
	if mode == "eachItem" {
		if len(inputItems) == 0 {
			return [][]model.Item{{}}, nil
		}

		var outputItems []model.Item
		for i, it := range inputItems {
			expr.Bind(vm, it, inputItems, execCtx)
			_ = vm.Set("$json", it.JSON)
			_ = vm.Set("$binary", it.Binary)
			_ = vm.Set("$itemIndex", i)

			val, err := vm.RunString(wrappedScript)
			if err != nil {
				return nil, fmt.Errorf("JavaScript failed for item %d: %w", i, err)
			}

			exported := val.Export()
			if exported == nil {
				if v := vm.Get("$json"); v != nil {
					if m, ok := v.Export().(map[string]interface{}); ok && len(m) > 0 {
						outputItems = append(outputItems, model.WithPair(model.Item{JSON: m, Binary: it.Binary}, it))
					}
				}
				continue
			}

			switch v := exported.(type) {
			case []map[string]interface{}:
				for _, raw := range v {
					item, pairErr := normalizeLinkedItem(raw, it.Binary, inputItems, execCtx, &it)
					if pairErr != nil {
						return nil, pairErr
					}
					outputItems = append(outputItems, item)
				}
			case []interface{}:
				for _, raw := range v {
					item, pairErr := normalizeLinkedItem(raw, it.Binary, inputItems, execCtx, &it)
					if pairErr != nil {
						return nil, pairErr
					}
					outputItems = append(outputItems, item)
				}
			default:
				item, pairErr := normalizeLinkedItem(v, it.Binary, inputItems, execCtx, &it)
				if pairErr != nil {
					return nil, pairErr
				}
				outputItems = append(outputItems, item)
			}
		}

		return [][]model.Item{outputItems}, nil
	}

	val, err := vm.RunString(wrappedScript)
	if err != nil {
		return nil, fmt.Errorf("JavaScript execution failed: %w", err)
	}

	exported := val.Export()
	var outputItems []model.Item

	switch v := exported.(type) {
	case []map[string]interface{}:
		for _, raw := range v {
			item, pairErr := normalizeLinkedItem(raw, nil, inputItems, execCtx, nil)
			if pairErr != nil {
				return nil, pairErr
			}
			outputItems = append(outputItems, item)
		}
	case []interface{}:
		for _, raw := range v {
			// Output positions do not identify source files after a reorder.
			item, pairErr := normalizeLinkedItem(raw, nil, inputItems, execCtx, nil)
			if pairErr != nil {
				return nil, pairErr
			}
			outputItems = append(outputItems, item)
		}
	case nil:
		outputItems = []model.Item{}
	default:
		var bin map[string]model.BinaryData
		if len(inputItems) > 0 {
			bin = inputItems[0].Binary
		}
		item, pairErr := normalizeLinkedItem(v, bin, inputItems, execCtx, nil)
		if pairErr != nil {
			return nil, pairErr
		}
		outputItems = append(outputItems, item)
	}

	return [][]model.Item{outputItems}, nil
}
