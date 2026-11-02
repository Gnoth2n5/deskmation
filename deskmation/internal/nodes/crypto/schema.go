package crypto

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Crypto
var Properties = []model.PropertyDefinition{
	{
		Name:        "action",
		DisplayName: "Action",
		Type:        "options",
		Default:     "hash",
		Description: "Thao tác mã hóa hoặc băm dữ liệu",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Hash (MD5, SHA)", Value: "hash"},
			{Name: "HMAC", Value: "hmac"},
			{Name: "Base64 Encode", Value: "base64Encode"},
			{Name: "Base64 Decode", Value: "base64Decode"},
		},
	},
	{
		Name:        "algorithm",
		DisplayName: "Algorithm",
		Type:        "options",
		Default:     "sha256",
		Description: "Thuật toán băm dữ liệu",
		Options: []model.PropertyOption{
			{Name: "SHA256", Value: "sha256"},
			{Name: "MD5", Value: "md5"},
			{Name: "SHA1", Value: "sha1"},
			{Name: "SHA512", Value: "sha512"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"hash", "hmac"},
			},
		},
	},
	{
		Name:        "value",
		DisplayName: "Value",
		Type:        "textarea",
		Default:     "",
		Placeholder: "Chuỗi ký tự cần xử lý hoặc {{ $json.data }}",
		Description: "Nội dung cần mã hóa, giải mã hoặc băm",
		Required:    true,
	},
	{
		Name:        "secretKey",
		DisplayName: "Secret Key",
		Type:        "string",
		Default:     "",
		Placeholder: "Khóa bí mật dùng cho HMAC",
		Description: "Khóa bí mật để tạo chữ ký số HMAC",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"hmac"},
			},
		},
	},
	{
		Name:        "encoding",
		DisplayName: "Output Encoding",
		Type:        "options",
		Default:     "hex",
		Description: "Định dạng kết quả đầu ra (Hexadecimal hoặc Base64)",
		Options: []model.PropertyOption{
			{Name: "Hexadecimal (hex)", Value: "hex"},
			{Name: "Base64", Value: "base64"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"hash", "hmac"},
			},
		},
	},
}

