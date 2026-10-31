package code

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Code
var Properties = []model.PropertyDefinition{
	{
		Name:        "jsCode",
		DisplayName: "JavaScript Code",
		Type:        "textarea",
		Default: `// $input.all() trả về tất cả items đầu vào
// $input.first() trả về item đầu tiên
// console.log() sẽ được ghi lại trong tab Output Logs

console.log("Đang xử lý dữ liệu...");
return $input.all().map(item => {
  return {
    ...item.json,
    processedAt: new Date().toISOString()
  };
});`,
		Placeholder: "// Viết mã JS xử lý dữ liệu ở đây...",
		Description: "Mã JavaScript chạy trên engine Goja nhúng siêu tốc, không cần cài Node.js",
		Required:    true,
	},
}
