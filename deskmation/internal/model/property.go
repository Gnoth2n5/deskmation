package model

// PropertyOption đại diện cho một lựa chọn trong danh sách Dropdown
type PropertyOption struct {
	Name        string      `json:"name"`                  // Nhãn hiển thị, ví dụ: "GET", "Equals (==)"
	Value       interface{} `json:"value"`                 // Giá trị thực tế, ví dụ: "GET", "equals"
	Description string      `json:"description,omitempty"` // Chú thích ngắn
}

// DisplayOptions quy định điều kiện ẩn/hiện thuộc tính (tương đương chuẩn n8n)
// Ví dụ: chỉ hiện Body khi {"show": {"method": ["POST", "PUT", "PATCH"]}}
type DisplayOptions struct {
	Show map[string][]interface{} `json:"show,omitempty"` // Hiển thị nếu field có giá trị trong mảng
	Hide map[string][]interface{} `json:"hide,omitempty"` // Ẩn nếu field có giá trị trong mảng
}

// PropertyDefinition đặc tả tham số cấu hình của một Node để Frontend tự render form động
type PropertyDefinition struct {
	Name           string               `json:"name"`                     // Tên định danh (vd: "url", "method")
	DisplayName    string               `json:"displayName"`              // Tên hiển thị người dùng (vd: "Request URL")
	Type           string               `json:"type"`                     // "string", "number", "boolean", "options", "textarea", "json"
	Default        interface{}          `json:"default,omitempty"`        // Giá trị mặc định
	Placeholder    string               `json:"placeholder,omitempty"`    // Placeholder text
	Description    string               `json:"description,omitempty"`    // Chú thích chi tiết
	Required       bool                 `json:"required,omitempty"`       // Bắt buộc nhập hay không
	Options        []PropertyOption     `json:"options,omitempty"`        // Danh sách lựa chọn (dành cho type "options")
	DisplayOptions *DisplayOptions      `json:"displayOptions,omitempty"` // Điều kiện ẩn/hiện động
	Properties     []PropertyDefinition `json:"properties,omitempty"`
	Min            *float64             `json:"min,omitempty"`
	Max            *float64             `json:"max,omitempty"`
}
