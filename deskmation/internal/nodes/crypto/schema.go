package crypto

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Crypto
var Properties = []model.PropertyDefinition{
	{
		Name:        "action",
		DisplayName: "Action",
		Type:        "options",
		Default:     "hash",
		Description: "Action to perform",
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
		Description: "Hash algorithm",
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
		Placeholder: "{{ $json.value }}",
		Description: "Value to compare or transform. Expressions are supported.",
		Required:    true,
	},
	{
		Name:        "secretKey",
		DisplayName: "Secret Key",
		Type:        "password",
		Default:     "",
		Placeholder: "HMAC secret key",
		Description: "Secret key for the HMAC",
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
		Description: "Output encoding",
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

func init() {
	for i := range Properties {
		if Properties[i].Name == "value" {
			Properties[i].DisplayOptions = &model.DisplayOptions{Hide: map[string][]interface{}{"binaryData": {true}}}
		}
	}
	Properties = append(Properties, model.PropertyDefinition{Name: "outputField", DisplayName: "Result field", Type: "string", Default: "result"}, model.PropertyDefinition{Name: "keepInput", DisplayName: "Keep input fields", Type: "boolean", Default: false}, model.PropertyDefinition{Name: "binaryData", DisplayName: "Hash binary data", Type: "boolean", Default: false}, model.PropertyDefinition{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"binaryData": {true}}}})
}

func init() {
	for i := range Properties {
		if Properties[i].Name == "binaryData" || Properties[i].Name == "binaryProperty" {
			if Properties[i].DisplayOptions == nil {
				Properties[i].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{}}
			}
			Properties[i].DisplayOptions.Show["action"] = []interface{}{"hash", "hmac"}
		}
	}
}
