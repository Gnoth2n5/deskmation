package datetime

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Date & Time
var Properties = []model.PropertyDefinition{
	{
		Name:        "action",
		DisplayName: "Action",
		Type:        "options",
		Default:     "formatDate",
		Description: "Thao tác xử lý ngày tháng",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Format a Date", Value: "formatDate"},
			{Name: "Add / Subtract Time (Calculate)", Value: "calculateDate"},
			{Name: "Time Between Two Dates", Value: "timeBetween"},
		},
	},
	{
		Name:        "date",
		DisplayName: "Date",
		Type:        "string",
		Default:     "",
		Placeholder: "now hoặc {{ $json.date }} hoặc 2026-11-02",
		Description: "Thời điểm cần xử lý (để trống hoặc 'now' để lấy thời gian hiện tại)",
	},
	{
		Name:        "secondDate",
		DisplayName: "Second Date",
		Type:        "string",
		Default:     "",
		Placeholder: "now hoặc 2026-12-01",
		Description: "Thời điểm thứ hai để tính khoảng cách thời gian",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"timeBetween"},
			},
		},
	},
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "add",
		Description: "Phép toán cộng hoặc trừ thời gian",
		Options: []model.PropertyOption{
			{Name: "Add Time", Value: "add"},
			{Name: "Subtract Time", Value: "subtract"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"calculateDate"},
			},
		},
	},
	{
		Name:        "amount",
		DisplayName: "Amount",
		Type:        "number",
		Default:     1,
		Description: "Số lượng thời gian cần cộng hoặc trừ",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"calculateDate"},
			},
		},
	},
	{
		Name:        "unit",
		DisplayName: "Unit",
		Type:        "options",
		Default:     "days",
		Description: "Đơn vị thời gian",
		Options: []model.PropertyOption{
			{Name: "Seconds", Value: "seconds"},
			{Name: "Minutes", Value: "minutes"},
			{Name: "Hours", Value: "hours"},
			{Name: "Days", Value: "days"},
			{Name: "Months", Value: "months"},
			{Name: "Years", Value: "years"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"calculateDate", "timeBetween"},
			},
		},
	},
	{
		Name:        "format",
		DisplayName: "Output Format",
		Type:        "options",
		Default:     "YYYY-MM-DD HH:mm:ss",
		Description: "Định dạng chuỗi ngày tháng xuất ra",
		Options: []model.PropertyOption{
			{Name: "YYYY-MM-DD HH:mm:ss", Value: "YYYY-MM-DD HH:mm:ss"},
			{Name: "YYYY-MM-DD", Value: "YYYY-MM-DD"},
			{Name: "DD/MM/YYYY", Value: "DD/MM/YYYY"},
			{Name: "RFC3339 (ISO 8601)", Value: "RFC3339"},
			{Name: "Custom", Value: "custom"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"formatDate", "calculateDate"},
			},
		},
	},
	{
		Name:        "customFormat",
		DisplayName: "Custom Format Pattern",
		Type:        "string",
		Default:     "2006-01-02 15:04:05",
		Placeholder: "YYYY/MM/DD hoặc standard Go format",
		Description: "Mẫu định dạng ngày tháng tùy biến",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"format": {"custom"},
			},
		},
	},
	{
		Name:        "timezone",
		DisplayName: "Timezone",
		Type:        "string",
		Default:     "Local",
		Placeholder: "Local, UTC, Asia/Ho_Chi_Minh",
		Description: "Múi giờ áp dụng khi xuất chuỗi thời gian",
	},
	{
		Name:        "outputField",
		DisplayName: "Output Field Name",
		Type:        "string",
		Default:     "date",
		Placeholder: "date hoặc formattedDate",
		Description: "Tên trường JSON lưu kết quả đầu ra",
	},
}

