package code

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Code
var Properties = []model.PropertyDefinition{
	{
		Name:        "mode",
		DisplayName: "Mode",
		Type:        "options",
		Default:     "all",
		Description: "Chế độ thực thi: Chạy một lần cho toàn bộ danh sách items hoặc chạy từng item",
		Options: []model.PropertyOption{
			{Name: "Run Once for All Items", Value: "all"},
			{Name: "Run Once for Each Item", Value: "eachItem"},
		},
	},
	{
		Name:        "jsCode",
		DisplayName: "JavaScript Code",
		Type:        "textarea",
		Default: `// $input.all() trả về tất cả items đầu vào (chế độ 'all')
// Trong chế độ 'eachItem', sử dụng trực tiếp $json và $itemIndex
// $now cung cấp thời gian ($now.iso, $now.unix, $now.year, ...)
// console.log() sẽ được ghi lại trong tab Output Logs

if (typeof $input !== 'undefined') {
  return $input.all().map(item => ({
    ...item.json,
    processedAt: $now.iso
  }));
} else {
  return {
    ...$json,
    itemIndex: $itemIndex,
    processedAt: $now.iso
  };
}`,
		Placeholder: "// Viết mã JS xử lý dữ liệu ở đây...",
		Description: "Mã JavaScript chạy trên engine Goja nhúng siêu tốc, không cần cài Node.js",
		Required:    true,
	},
}
