package model

import "time"

// Credential đại diện cho một bộ thông tin xác thực (API Key, Bearer Token, v.v.)
type Credential struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Type          string                 `json:"type"`                    // e.g. "httpBearerAuth", "httpHeaderAuth", "httpBasicAuth"
	Data          map[string]interface{} `json:"data,omitempty"`          // Plaintext data (chỉ trong RAM)
	DataEncrypted string                 `json:"dataEncrypted,omitempty"` // AES-256-GCM cipher text lưu trong SQLite
	CreatedAt     time.Time              `json:"createdAt"`
	UpdatedAt     time.Time              `json:"updatedAt"`
}

// CredentialSummary thông tin tóm tắt không chứa dữ liệu nhạy cảm cho UI
type CredentialSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CredentialTypeDescriptor định nghĩa cấu trúc của một loại credential
type CredentialTypeDescriptor struct {
	Type        string               `json:"type"`
	DisplayName string               `json:"displayName"`
	Description string               `json:"description"`
	Properties  []PropertyDefinition `json:"properties"`
}
