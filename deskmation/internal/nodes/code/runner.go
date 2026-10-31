package code

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"deskmation/internal/model"
	"github.com/dop251/goja"
)

// Execute khởi tạo môi trường Goja và chạy đoạn mã JavaScript
func (n *CodeNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	jsCode, _ := node.Parameters["jsCode"].(string)
	if strings.TrimSpace(jsCode) == "" {
		return [][]model.Item{inputItems}, nil
	}

	vm := goja.New()

	// 1. Intercept console.log để ghi lại logs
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
			execCtx.AppendNodeLog(node.ID, msg)
		}
		return goja.Undefined()
	})
	_ = consoleObj.Set("warn", func(call goja.FunctionCall) goja.Value {
		msg := "[WARN] " + fmt.Sprintf("%v", call.Argument(0).Export())
		if execCtx != nil {
			execCtx.AppendNodeLog(node.ID, msg)
		}
		return goja.Undefined()
	})
	_ = consoleObj.Set("error", func(call goja.FunctionCall) goja.Value {
		msg := "[ERROR] " + fmt.Sprintf("%v", call.Argument(0).Export())
		if execCtx != nil {
			execCtx.AppendNodeLog(node.ID, msg)
		}
		return goja.Undefined()
	})
	_ = vm.Set("console", consoleObj)

	// 2. Thiết lập đối tượng $input tương thích chuẩn n8n
	var rawInputList []map[string]interface{}
	for _, it := range inputItems {
		rawInputList = append(rawInputList, map[string]interface{}{
			"json": it.JSON,
		})
	}

	inputObj := vm.NewObject()
	_ = inputObj.Set("all", func(call goja.FunctionCall) goja.Value {
		return vm.ToValue(rawInputList)
	})
	_ = inputObj.Set("first", func(call goja.FunctionCall) goja.Value {
		if len(rawInputList) > 0 {
			return vm.ToValue(rawInputList[0])
		}
		return vm.ToValue(map[string]interface{}{"json": map[string]interface{}{}})
	})
	_ = vm.Set("$input", inputObj)

	// Bọc code người dùng trong một hàm IIFE để hỗ trợ return
	wrappedScript := fmt.Sprintf("(function() {\n%s\n})()", jsCode)

	val, err := vm.RunString(wrappedScript)
	if err != nil {
		return nil, fmt.Errorf("lỗi thực thi JavaScript: %w", err)
	}

	exported := val.Export()
	var outputItems []model.Item

	switch v := exported.(type) {
	case []interface{}:
		for _, raw := range v {
			if m, ok := raw.(map[string]interface{}); ok {
				if innerJSON, hasJSON := m["json"].(map[string]interface{}); hasJSON {
					outputItems = append(outputItems, model.Item{JSON: innerJSON})
				} else {
					outputItems = append(outputItems, model.Item{JSON: m})
				}
			} else {
				outputItems = append(outputItems, model.Item{JSON: map[string]interface{}{"value": raw}})
			}
		}
	case map[string]interface{}:
		if innerJSON, hasJSON := v["json"].(map[string]interface{}); hasJSON {
			outputItems = append(outputItems, model.Item{JSON: innerJSON})
		} else {
			outputItems = append(outputItems, model.Item{JSON: v})
		}
	case nil:
		outputItems = []model.Item{}
	default:
		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{"result": v},
		})
	}

	return [][]model.Item{outputItems}, nil
}
