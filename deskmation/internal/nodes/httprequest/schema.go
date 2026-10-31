package httprequest

import "deskmation/internal/model"

// Properties định nghĩa toàn bộ schema cấu hình cho node HTTP Request
var Properties = []model.PropertyDefinition{
	{
		Name:        "executeMode",
		DisplayName: "Execution Mode",
		Type:        "options",
		Default:     "all",
		Description: "Chạy 1 lần cho toàn bộ dữ liệu hoặc chạy lặp riêng cho từng item đầu vào",
		Options: []model.PropertyOption{
			{Name: "Run Once for All Items (Batch)", Value: "all"},
			{Name: "Run for Each Item (Looping)", Value: "eachItem"},
		},
	},
	{
		Name:        "concurrency",
		DisplayName: "Concurrency (Parallel Workers)",
		Type:        "number",
		Default:     5,
		Description: "Số lượng request thực thi song song đồng thời (1-10 workers)",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"executeMode": {"eachItem"},
			},
		},
	},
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
		Name:        "responseFormat",
		DisplayName: "Response Format",
		Type:        "options",
		Default:     "json",
		Description: "Định dạng kết quả trả về từ server (JSON hoặc Tải tệp tin nhị phân)",
		Options: []model.PropertyOption{
			{Name: "JSON / Text Response", Value: "json"},
			{Name: "File / Binary (Download Stream)", Value: "file"},
		},
	},
	{
		Name:        "queryParameters",
		DisplayName: "Query Parameters (Key-Value Builder)",
		Type:        "fixedCollection",
		Placeholder: "Parameter Name (vd: limit, page)",
		Description: "Thêm các tham số URL query trực quan dạng Key - Value",
	},
	{
		Name:        "headerParameters",
		DisplayName: "Headers (Key-Value Builder)",
		Type:        "fixedCollection",
		Placeholder: "Header Name (vd: Accept, X-API-KEY)",
		Description: "Thêm các HTTP Headers tùy chỉnh trực quan dạng Key - Value (hỗ trợ {{ $json }})",
	},
	{
		Name:        "headers",
		DisplayName: "Custom Headers (JSON Text)",
		Type:        "textarea",
		Default:     "{}",
		Placeholder: `{"Accept": "application/json", "User-Agent": "Deskmation/1.0"}`,
		Description: "Hoặc nhập JSON object cho các headers phức tạp",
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
		Name:        "sendBinary",
		DisplayName: "Upload Binary File (Multipart Form-Data)",
		Type:        "boolean",
		Default:     false,
		Description: "Bật để upload tệp tin nhị phân (ảnh, tài liệu, video) lên API",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"method": {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "binaryUploadField",
		DisplayName: "Form-Data Field Name",
		Type:        "string",
		Default:     "file",
		Placeholder: "file hoặc attachment",
		Description: "Tên trường multipart (Key) của tệp tin gửi đi",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"sendBinary": {true},
				"method":     {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "binaryFilePath",
		DisplayName: "File Path to Upload",
		Type:        "string",
		Default:     "",
		Placeholder: "C:\\Users\\User\\photo.jpg (bỏ trống nếu lấy từ node trước)",
		Description: "Đường dẫn file trên ổ đĩa để upload (bỏ trống sẽ tự động lấy từ binary.data của node trước)",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"sendBinary": {true},
				"method":     {"POST", "PUT", "PATCH"},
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
	{
		Name:        "paginate",
		DisplayName: "Auto-Pagination",
		Type:        "boolean",
		Default:     false,
		Description: "Tự động gửi request lặp để thu thập tất cả các trang dữ liệu",
	},
	{
		Name:        "nextUrlPath",
		DisplayName: "Next Page URL Path",
		Type:        "string",
		Default:     "data.next_page_url",
		Placeholder: "data.next_page hoặc links.next",
		Description: "Trường JSON chứa đường dẫn tới trang tiếp theo trong response",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"paginate": {true},
			},
		},
	},
	{
		Name:        "maxPages",
		DisplayName: "Max Pages to Fetch",
		Type:        "number",
		Default:     5,
		Description: "Số trang tối đa cần thu thập (chống lặp vô tận, tối đa 50)",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"paginate": {true},
			},
		},
	},
}
