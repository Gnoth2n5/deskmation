package httprequest

import "deskmation/internal/model"

// Properties định nghĩa toàn bộ schema cấu hình cho node HTTP Request
var Properties = []model.PropertyDefinition{
	{
		Name:        "url",
		DisplayName: "URL",
		Type:        "string",
		Default:     "https://httpbin.org/json",
		Placeholder: "https://api.example.com/data",
		Description: "Địa chỉ HTTP endpoint cần gửi yêu cầu",
		Required:    true,
	},
	{
		Name:        "method",
		DisplayName: "Method",
		Type:        "options",
		Default:     "GET",
		Description: "Phương thức HTTP",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "GET", Value: "GET"},
			{Name: "POST", Value: "POST"},
			{Name: "PUT", Value: "PUT"},
			{Name: "DELETE", Value: "DELETE"},
			{Name: "PATCH", Value: "PATCH"},
		},
	},
	{
		Name:        "headers",
		DisplayName: "Custom Headers (JSON)",
		Type:        "textarea",
		Default:     "{}",
		Placeholder: `{"Accept": "application/json", "User-Agent": "Deskmation/1.0"}`,
		Description: "Các HTTP headers bổ sung dưới định dạng JSON object",
	},
	{
		Name:        "sendBody",
		DisplayName: "Send Body",
		Type:        "boolean",
		Default:     false,
		Description: "Bật để gửi kèm payload dữ liệu trong request",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"method": {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "body",
		DisplayName: "Request Body (JSON)",
		Type:        "textarea",
		Default:     "{}",
		Placeholder: `{"key": "value"}`,
		Description: "Dữ liệu payload gửi kèm",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"sendBody": {true},
				"method":   {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "retryOnFail",
		DisplayName: "Retry on Failure",
		Type:        "boolean",
		Default:     false,
		Description: "Tự động gửi lại yêu cầu khi gặp lỗi mạng hoặc HTTP 5xx",
	},
	{
		Name:        "maxRetries",
		DisplayName: "Max Retries",
		Type:        "number",
		Default:     3,
		Description: "Số lần thử lại tối đa (1-5)",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"retryOnFail": {true},
			},
		},
	},
	{
		Name:        "retryDelayMs",
		DisplayName: "Retry Delay (ms)",
		Type:        "number",
		Default:     1000,
		Description: "Khoảng thời gian chờ giữa các lần thử lại (milliseconds)",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"retryOnFail": {true},
			},
		},
	},
}
