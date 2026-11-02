package htmlextract

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node HTML Extract
var Properties = []model.PropertyDefinition{
	{
		Name:        "source",
		DisplayName: "Source HTML",
		Type:        "textarea",
		Default:     "{{ $json.data }}",
		Placeholder: "<html>...</html> hoặc {{ $json.data }}",
		Description: "Chuỗi mã nguồn HTML cần bóc tách dữ liệu",
		Required:    true,
	},
	{
		Name:        "cssSelector",
		DisplayName: "CSS Selector",
		Type:        "string",
		Default:     "h1",
		Placeholder: "h1.entry-title, a.link, table tr td",
		Description: "Bộ chọn CSS (CSS Selector) của phần tử cần trích xuất",
		Required:    true,
	},
	{
		Name:        "attribute",
		DisplayName: "Attribute to Extract",
		Type:        "options",
		Default:     "text",
		Description: "Thuộc tính cần lấy: Văn bản bên trong (text), Mã HTML (html), hoặc thuộc tính thẻ (href, src...)",
		Options: []model.PropertyOption{
			{Name: "Text Content", Value: "text"},
			{Name: "HTML Content", Value: "html"},
			{Name: "Link Target (href)", Value: "href"},
			{Name: "Image Source (src)", Value: "src"},
			{Name: "Title (title)", Value: "title"},
			{Name: "Class (class)", Value: "class"},
		},
	},
	{
		Name:        "key",
		DisplayName: "Output Key Name",
		Type:        "string",
		Default:     "result",
		Placeholder: "title hoặc link",
		Description: "Tên trường JSON đầu ra chứa kết quả trích xuất",
	},
	{
		Name:        "returnAll",
		DisplayName: "Return All Matches",
		Type:        "boolean",
		Default:     false,
		Description: "Lấy tất cả các phần tử khớp dưới dạng mảng (Array) hay chỉ lấy phần tử đầu tiên",
	},
}

