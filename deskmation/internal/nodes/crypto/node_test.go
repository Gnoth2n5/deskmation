package crypto

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestCrypto_Hash(t *testing.T) {
	n := &CryptoNode{}

	// MD5 of "hello" is 5d41402abc4b2a76b9719d911017c592
	md5Node := &model.Node{
		ID:   "md5_1",
		Type: "deskmation.crypto",
		Parameters: map[string]interface{}{
			"action":    "hash",
			"algorithm": "md5",
			"value":     "hello",
			"encoding":  "hex",
		},
	}
	res, err := n.Execute(context.Background(), nil, md5Node, nil)
	if err != nil {
		t.Fatalf("MD5 failed: %v", err)
	}
	if res[0][0].JSON["result"] != "5d41402abc4b2a76b9719d911017c592" {
		t.Errorf("Expected 5d41402abc4b2a76b9719d911017c592, got %v", res[0][0].JSON["result"])
	}

	// SHA256 of "hello" is 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
	shaNode := &model.Node{
		ID:   "sha_1",
		Type: "deskmation.crypto",
		Parameters: map[string]interface{}{
			"action":    "hash",
			"algorithm": "sha256",
			"value":     "hello",
			"encoding":  "hex",
		},
	}
	res2, err := n.Execute(context.Background(), nil, shaNode, nil)
	if err != nil {
		t.Fatalf("SHA256 failed: %v", err)
	}
	if res2[0][0].JSON["result"] != "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" {
		t.Errorf("Unexpected SHA256: %v", res2[0][0].JSON["result"])
	}

	// SHA256 with Base64 encoding
	shaB64Node := &model.Node{
		ID:   "sha_b64",
		Type: "deskmation.crypto",
		Parameters: map[string]interface{}{
			"action":    "hash",
			"algorithm": "sha256",
			"value":     "hello",
			"encoding":  "base64",
		},
	}
	res3, err := n.Execute(context.Background(), nil, shaB64Node, nil)
	if err != nil {
		t.Fatalf("SHA256 Base64 failed: %v", err)
	}
	if res3[0][0].JSON["result"] != "LPJNul+wow4m6DsqxbninhsWHlwfp0JecwQzYpOLmCQ=" {
		t.Errorf("Unexpected SHA256 Base64: %v", res3[0][0].JSON["result"])
	}

	// Unsupported algorithm
	badAlgNode := &model.Node{
		ID:   "bad_alg",
		Type: "deskmation.crypto",
		Parameters: map[string]interface{}{
			"action":    "hash",
			"algorithm": "sha3_unknown",
			"value":     "hello",
		},
	}
	if _, err := n.Execute(context.Background(), nil, badAlgNode, nil); err == nil {
		t.Errorf("Expected error for unsupported algorithm, got nil")
	}
}

func TestCrypto_HMAC(t *testing.T) {
	n := &CryptoNode{}
	hmacNode := &model.Node{
		ID:   "hmac_1",
		Type: "deskmation.crypto",
		Parameters: map[string]interface{}{
			"action":    "hmac",
			"algorithm": "sha256",
			"value":     "message",
			"secretKey": "secret",
			"encoding":  "hex",
		},
	}
	res, err := n.Execute(context.Background(), nil, hmacNode, nil)
	if err != nil {
		t.Fatalf("HMAC failed: %v", err)
	}
	// HMAC-SHA256 of "message" with "secret" is 8b5f48702995c1598c573db1e21866a9b825d4a794d169d7060a03605796360b
	expected := "8b5f48702995c1598c573db1e21866a9b825d4a794d169d7060a03605796360b"
	if res[0][0].JSON["result"] != expected {
		t.Errorf("Expected %s, got %v", expected, res[0][0].JSON["result"])
	}
}

func TestCrypto_Base64(t *testing.T) {
	n := &CryptoNode{}

	// Encode
	encNode := &model.Node{
		ID:   "b64_enc",
		Type: "deskmation.crypto",
		Parameters: map[string]interface{}{
			"action": "base64Encode",
			"value":  "Deskmation Automation",
		},
	}
	res, err := n.Execute(context.Background(), nil, encNode, nil)
	if err != nil {
		t.Fatalf("Base64 encode failed: %v", err)
	}
	encoded, _ := res[0][0].JSON["result"].(string)
	if encoded != "RGVza21hdGlvbiBBdXRvbWF0aW9u" {
		t.Errorf("Expected RGVza21hdGlvbiBBdXRvbWF0aW9u, got %s", encoded)
	}

	// Decode
	decNode := &model.Node{
		ID:   "b64_dec",
		Type: "deskmation.crypto",
		Parameters: map[string]interface{}{
			"action": "base64Decode",
			"value":  encoded,
		},
	}
	res2, err := n.Execute(context.Background(), nil, decNode, nil)
	if err != nil {
		t.Fatalf("Base64 decode failed: %v", err)
	}
	decoded, _ := res2[0][0].JSON["result"].(string)
	if decoded != "Deskmation Automation" {
		t.Errorf("Expected 'Deskmation Automation', got %s", decoded)
	}
}

