package expr

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"deskmation/internal/model"
	"github.com/dop251/goja"
)

var exprRegex = regexp.MustCompile(`\{\{([\s\S]+?)\}\}`)

// EvaluateString phân giải một chuỗi có chứa các biểu thức {{ ... }}
func EvaluateString(tmpl string, currentItem model.Item, allItems []model.Item, execCtx *model.ExecutionContext) (string, error) {
	if strings.HasPrefix(tmpl, "={{") || strings.HasPrefix(tmpl, "= {{") {
		tmpl = strings.TrimPrefix(tmpl, "=")
	}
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
		switch v := val.(type) {
		case map[string]interface{}, []interface{}:
			b, _ := json.Marshal(v)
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
		if strings.HasPrefix(v, "={{") || strings.HasPrefix(v, "= {{") {
			v = strings.TrimPrefix(v, "=")
		}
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
	ctx := context.Background()
	if execCtx != nil && execCtx.Context != nil {
		ctx = execCtx.Context
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	vm := goja.New()
	stop := context.AfterFunc(ctx, func() { vm.Interrupt(ctx.Err()) })
	defer stop()

	Bind(vm, currentItem, allItems, execCtx)

	val, err := vm.RunString(code)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("Expression '{{ %s }}' failed: %w", code, err)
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
