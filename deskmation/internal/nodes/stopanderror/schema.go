package stopanderror

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Stop and Error
var Properties = []model.PropertyDefinition{
	{
		Name:        "errorMessage",
		DisplayName: "Error Message",
		Type:        "textarea",
		Default:     "Workflow stopped with an error",
		Placeholder: "Dừng tiến trình do đơn hàng #{{ $json.orderId }} không hợp lệ",
		Description: "Thông báo lỗi gây dừng toàn bộ quy trình (hỗ trợ biểu thức {{ $json }})",
		Required:    true,
	},
}

