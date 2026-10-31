package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"deskmation/internal/model"
)

type HTTPRequestNode struct {
	client *http.Client
}

func init() {
	DefaultRegistry().Register(&HTTPRequestNode{
		client: &http.Client{Timeout: 30 * time.Second},
	})
}

func (n *HTTPRequestNode) Descriptor() NodeDescriptor {
	return NodeDescriptor{
		Type:        "deskmation.httpRequest",
		Name:        "HTTP Request",
		Category:    "action",
		Description: "Gửi REST API request (GET, POST, PUT, DELETE) và trả về kết quả JSON",
		Icon:        "globe",
		Outputs:     []string{"main"},
	}
}

func (n *HTTPRequestNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	url, _ := node.Parameters["url"].(string)
	if url == "" {
		url = "https://httpbin.org/json"
	}

	method, _ := node.Parameters["method"].(string)
	if method == "" {
		method = "GET"
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), url, nil)
	if err != nil {
		return nil, fmt.Errorf("tạo HTTP request thất bại: %w", err)
	}

	resp, err := n.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("thực thi HTTP request thất bại: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("đọc HTTP response thất bại: %w", err)
	}

	var jsonResult map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &jsonResult); err != nil {
		jsonResult = map[string]interface{}{
			"data":       string(bodyBytes),
			"statusCode": resp.StatusCode,
		}
	} else {
		jsonResult["statusCode"] = resp.StatusCode
	}

	return [][]model.Item{
		{
			{
				JSON: jsonResult,
			},
		},
	}, nil
}
