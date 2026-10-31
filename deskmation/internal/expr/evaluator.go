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

// EvaluateString phân giải một chuỗi có chứa các biểu thức {{ ... }}
func EvaluateString(tmpl string, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (string, error) {
	if !strings.Contains(tmpl, "{{") {
		return tmpl, nil
	}

	trimmed := strings.TrimSpace(tmpl)
	if strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") && !strings.Contains(trimmed[2:len(trimmed)-2], "{{") {
		val, err := evalCode(strings.TrimSpace(trimmed[2:len(trimmed)-2]), currentItem, allItems, execCtx)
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

	var evalErr error
	result := exprRegex.ReplaceAllStringFunc(tmpl, func(match string) string {
		if evalErr != nil {
			return match
		}
		val, err := evalCode(strings.TrimSpace(match[2:len(match)-2]), currentItem, allItems, execCtx)
		if err != nil {
			evalErr = err
			return match
		}
		if val == nil {
			return ""
		}
		return fmt.Sprintf("%v", val)
	})

	return result, evalErr
}

// EvaluateValue duyệt đệ quy map, slice, string để giải mã mọi biểu thức
func EvaluateValue(val interface{}, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (interface{}, error) {
	switch v := val.(type) {
	case string:
		trimmed := strings.TrimSpace(v)
		if strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") && !strings.Contains(trimmed[2:len(trimmed)-2], "{{") {
			return evalCode(strings.TrimSpace(trimmed[2:len(trimmed)-2]), currentItem, allItems, execCtx)
		}
		return EvaluateString(v, currentItem, allItems, execCtx)
	case map[string]interface{}:
		res := make(map[string]interface{}, len(v))
		for k, child := range v {
			evaluatedChild, err := EvaluateValue(child, currentItem, allItems, execCtx)
			if err != nil {
				return nil, err
			}
			res[k] = evaluatedChild
		}
		return res, nil
	case []interface{}:
		res := make([]interface{}, len(v))
		for i, child := range v {
			evaluatedChild, err := EvaluateValue(child, currentItem, allItems, execCtx)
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
func evalCode(code string, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (interface{}, error) {
	vm := goja.New()

	if currentItem.JSON == nil {
		currentItem.JSON = make(map[string]interface{})
	}
	_ = vm.Set("$json", currentItem.JSON)

	var rawAllItems []map[string]interface{}
	for _, it := range allItems {
		rawAllItems = append(rawAllItems, map[string]interface{}{"json": it.JSON})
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

	nodeObj := vm.NewObject()
	if execCtx != nil && execCtx.Workflow != nil {
		for _, n := range execCtx.Workflow.Nodes {
			outputs := execCtx.GetNodeOutput(n.ID, 0)
			nodeJSON := make(map[string]interface{})
			if len(outputs) > 0 {
				nodeJSON = outputs[0].JSON
			}
			inner := map[string]interface{}{"json": nodeJSON}
			_ = nodeObj.Set(n.Name, inner)
			if n.Name != n.ID {
				_ = nodeObj.Set(n.ID, inner)
			}
		}
	}
	_ = vm.Set("$node", nodeObj)

	val, err := vm.RunString(code)
	if err != nil {
		return nil, fmt.Errorf("lỗi đánh giá biểu thức '{{ %s }}': %w", code, err)
	}
	return val.Export(), nil
}

// ExtractField truy xuất nested key như "data.user.name"
func ExtractField(data map[string]interface{}, path string) interface{} {
	if data == nil {
		return nil
	}
	if val, ok := data[path]; ok {
		return val
	}
	var current interface{} = data
	for _, part := range strings.Split(path, ".") {
		if m, ok := current.(map[string]interface{}); ok {
			current = m[part]
		} else {
			return nil
		}
	}
	return current
}
