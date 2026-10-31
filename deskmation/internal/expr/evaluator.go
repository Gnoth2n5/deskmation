package expr

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"deskmation/internal/model"
	"github.com/dop251/goja"
)

var exprRegex = regexp.MustCompile(`\{\{([\s\S]+?)\}\}`)

// Evaluator xử lý phân giải biểu thức chuẩn n8n (VD: {{ $json.name }}, {{ $input.first().json.id }})
type Evaluator struct{}

var defaultEvaluator = &Evaluator{}

// Default trả về singleton Evaluator
func Default() *Evaluator {
	return defaultEvaluator
}

// EvaluateString phân giải một chuỗi có chứa các biểu thức {{ ... }}
func (e *Evaluator) EvaluateString(tmpl string, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (string, error) {
	if !strings.Contains(tmpl, "{{") {
		return tmpl, nil
	}

	trimmed := strings.TrimSpace(tmpl)
	// Trường hợp chuỗi chỉ chứa đúng 1 biểu thức: {{ code }}
	if strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") && !strings.Contains(trimmed[2:len(trimmed)-2], "{{") {
		code := strings.TrimSpace(trimmed[2 : len(trimmed)-2])
		val, err := e.evalCode(code, currentItem, allItems, execCtx)
		if err != nil {
			return "", err
		}
		if val == nil {
			return "", nil
		}
		if m, ok := val.(map[string]interface{}); ok {
			b, _ := json.Marshal(m)
			return string(b), nil
		}
		if s, ok := val.([]interface{}); ok {
			b, _ := json.Marshal(s)
			return string(b), nil
		}
		return fmt.Sprintf("%v", val), nil
	}

	// Trường hợp chuỗi nhúng nhiều biểu thức: "https://api.com/users/{{ $json.id }}/detail"
	var evalErr error
	result := exprRegex.ReplaceAllStringFunc(tmpl, func(match string) string {
		if evalErr != nil {
			return match
		}
		code := strings.TrimSpace(match[2 : len(match)-2])
		val, err := e.evalCode(code, currentItem, allItems, execCtx)
		if err != nil {
			evalErr = err
			return match
		}
		if val == nil {
			return ""
		}
		return fmt.Sprintf("%v", val)
	})

	if evalErr != nil {
		return "", evalErr
	}

	return result, nil
}

// EvaluateValue duyệt đệ quy map, slice, string để giải mã mọi biểu thức
func (e *Evaluator) EvaluateValue(val interface{}, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (interface{}, error) {
	switch v := val.(type) {
	case string:
		trimmed := strings.TrimSpace(v)
		// Nếu là biểu thức đơn độc và có thể trả về object/number/bool nguyên bản
		if strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") && !strings.Contains(trimmed[2:len(trimmed)-2], "{{") {
			code := strings.TrimSpace(trimmed[2 : len(trimmed)-2])
			return e.evalCode(code, currentItem, allItems, execCtx)
		}
		return e.EvaluateString(v, currentItem, allItems, execCtx)
	case map[string]interface{}:
		res := make(map[string]interface{}, len(v))
		for k, child := range v {
			evaluatedChild, err := e.EvaluateValue(child, currentItem, allItems, execCtx)
			if err != nil {
				return nil, err
			}
			res[k] = evaluatedChild
		}
		return res, nil
	case []interface{}:
		res := make([]interface{}, len(v))
		for i, child := range v {
			evaluatedChild, err := e.EvaluateValue(child, currentItem, allItems, execCtx)
			if err != nil {
				return nil, err
			}
			res[i] = evaluatedChild
		}
		return res, nil
	default:
		return val, nil
	}
}

// evalCode khởi tạo môi trường Goja nhẹ và thực thi đoạn mã JS
func (e *Evaluator) evalCode(code string, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (interface{}, error) {
	vm := goja.New()

	// 1. Biến $json: truy cập dữ liệu của item hiện tại
	if currentItem.JSON == nil {
		currentItem.JSON = make(map[string]interface{})
	}
	_ = vm.Set("$json", currentItem.JSON)

	// 2. Biến $item: $item(0) hoặc $item("0")
	var rawAllItems []map[string]interface{}
	for _, it := range allItems {
		rawAllItems = append(rawAllItems, map[string]interface{}{
			"json": it.JSON,
		})
	}
	_ = vm.Set("$item", func(call goja.FunctionCall) goja.Value {
		idx := int(call.Argument(0).ToInteger())
		if idx >= 0 && idx < len(rawAllItems) {
			return vm.ToValue(rawAllItems[idx])
		}
		if len(rawAllItems) > 0 {
			return vm.ToValue(rawAllItems[0])
		}
		return vm.ToValue(map[string]interface{}{"json": currentItem.JSON})
	})

	// 3. Biến $input: $input.all(), $input.first()
	inputObj := vm.NewObject()
	_ = inputObj.Set("all", func(call goja.FunctionCall) goja.Value {
		return vm.ToValue(rawAllItems)
	})
	_ = inputObj.Set("first", func(call goja.FunctionCall) goja.Value {
		if len(rawAllItems) > 0 {
			return vm.ToValue(rawAllItems[0])
		}
		return vm.ToValue(map[string]interface{}{"json": currentItem.JSON})
	})
	_ = vm.Set("$input", inputObj)

	// 4. Biến $node: $node["NodeName"].json
	nodeObj := vm.NewObject()
	if execCtx != nil && execCtx.Workflow != nil {
		// Tạo lookup map cho các node trước đó
		for _, n := range execCtx.Workflow.Nodes {
			nName := n.Name
			nID := n.ID
			outputs := execCtx.GetNodeOutput(nID, 0)
			var nodeJSON map[string]interface{}
			if len(outputs) > 0 {
				nodeJSON = outputs[0].JSON
			} else {
				nodeJSON = make(map[string]interface{})
			}

			inner := map[string]interface{}{
				"json": nodeJSON,
			}
			_ = nodeObj.Set(nName, inner)
			if nName != nID {
				_ = nodeObj.Set(nID, inner)
			}
		}
	}
	_ = vm.Set("$node", nodeObj)

	// Thực thi biểu thức JS
	val, err := vm.RunString(code)
	if err != nil {
		return nil, fmt.Errorf("lỗi đánh giá biểu thức '{{ %s }}': %w", code, err)
	}

	return val.Export(), nil
}

// EvaluateString tiện ích tĩnh nhanh
func EvaluateString(tmpl string, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (string, error) {
	return defaultEvaluator.EvaluateString(tmpl, currentItem, allItems, execCtx)
}

// EvaluateValue tiện ích tĩnh nhanh
func EvaluateValue(val interface{}, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (interface{}, error) {
	return defaultEvaluator.EvaluateValue(val, currentItem, allItems, execCtx)
}
