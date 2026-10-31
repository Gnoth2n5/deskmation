package nodes

import (
	"context"
	"fmt"

	"deskmation/internal/model"
	"github.com/dop251/goja"
)

type CodeNode struct{}

func init() {
	DefaultRegistry().Register(&CodeNode{})
}

func (n *CodeNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.code",
		Name:        "Code (JavaScript)",
		Category:    "action",
		Description: "Thực thi mã JavaScript để tính toán và biến đổi dữ liệu ($input)",
		Icon:        "code",
		Outputs:     []string{"main"},
	}
}

func (n *CodeNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	jsCode, _ := node.Parameters["jsCode"].(string)
	if jsCode == "" {
		// Mặc định trả về nguyên input items
		jsCode = `return $input.all();`
	}

	vm := goja.New()

	// Chuyển đổi inputItems thành đối tượng thuần JS
	rawItems := make([]map[string]interface{}, 0, len(inputItems))
	for _, it := range inputItems {
		rawItems = append(rawItems, map[string]interface{}{
			"json": it.JSON,
		})
	}

	// Đưa đối tượng $input vào môi trường thực thi (tương thích n8n)
	inputHelper := map[string]interface{}{
		"all": func() []map[string]interface{} {
			return rawItems
		},
		"first": func() map[string]interface{} {
			if len(rawItems) > 0 {
				return rawItems[0]
			}
			return nil
		},
		"item": func(index int) map[string]interface{} {
			if index >= 0 && index < len(rawItems) {
				return rawItems[index]
			}
			return nil
		},
	}

	if err := vm.Set("$input", inputHelper); err != nil {
		return nil, fmt.Errorf("không thể khởi tạo $input trong JS: %w", err)
	}

	// Bọc đoạn mã của người dùng trong một function để xử lý câu lệnh `return ...`
	wrappedScript := fmt.Sprintf("(function() {\n%s\n})()", jsCode)

	res, err := vm.RunString(wrappedScript)
	if err != nil {
		return nil, fmt.Errorf("lỗi thực thi mã JavaScript: %w", err)
	}

	// Đọc kết quả trả về từ JS
	exported := res.Export()
	outputItems := make([]model.Item, 0)

	// Nếu trả về mảng các item (ví dụ [{ json: ... }])
	if list, ok := exported.([]interface{}); ok {
		for _, rawElem := range list {
			if itMap, ok := rawElem.(map[string]interface{}); ok {
				if jsonField, hasJSON := itMap["json"].(map[string]interface{}); hasJSON {
					outputItems = append(outputItems, model.Item{JSON: jsonField})
				} else {
					outputItems = append(outputItems, model.Item{JSON: itMap})
				}
			}
		}
	} else if singleMap, ok := exported.(map[string]interface{}); ok {
		// Nếu trả về 1 object đơn lẻ
		if jsonField, hasJSON := singleMap["json"].(map[string]interface{}); hasJSON {
			outputItems = append(outputItems, model.Item{JSON: jsonField})
		} else {
			outputItems = append(outputItems, model.Item{JSON: singleMap})
		}
	} else if exported != nil {
		// Giá trị nguyên thủy (string/number/bool)
		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{"result": exported},
		})
	}

	return [][]model.Item{outputItems}, nil
}
