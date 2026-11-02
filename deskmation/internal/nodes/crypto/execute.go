package crypto

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func getHasher(algorithm string) (func() hash.Hash, error) {
	switch strings.ToLower(algorithm) {
	case "md5":
		return md5.New, nil
	case "sha1":
		return sha1.New, nil
	case "sha256":
		return sha256.New, nil
	case "sha512":
		return sha512.New, nil
	default:
		return nil, fmt.Errorf("thuật toán '%s' không được hỗ trợ (chỉ hỗ trợ: md5, sha1, sha256, sha512)", algorithm)
	}
}

// Execute thực hiện các thao tác crypto
func (n *CryptoNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	action, _ := node.Parameters["action"].(string)
	algorithm, _ := node.Parameters["algorithm"].(string)
	if algorithm == "" {
		algorithm = "sha256"
	}
	rawVal, _ := node.Parameters["value"].(string)
	rawSecret, _ := node.Parameters["secretKey"].(string)
	encoding, _ := node.Parameters["encoding"].(string)
	if encoding == "" {
		encoding = "hex"
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		valStr, _ := expr.EvaluateString(rawVal, item, itemsToProcess, execCtx)
		secretStr, _ := expr.EvaluateString(rawSecret, item, itemsToProcess, execCtx)

		var resultStr string

		switch action {
		case "hash":
			hasherFunc, err := getHasher(algorithm)
			if err != nil {
				return nil, err
			}
			h := hasherFunc()
			h.Write([]byte(valStr))
			sum := h.Sum(nil)
			if encoding == "base64" {
				resultStr = base64.StdEncoding.EncodeToString(sum)
			} else {
				resultStr = hex.EncodeToString(sum)
			}

		case "hmac":
			hasherFunc, err := getHasher(algorithm)
			if err != nil {
				return nil, err
			}
			mac := hmac.New(hasherFunc, []byte(secretStr))
			mac.Write([]byte(valStr))
			sum := mac.Sum(nil)
			if encoding == "base64" {
				resultStr = base64.StdEncoding.EncodeToString(sum)
			} else {
				resultStr = hex.EncodeToString(sum)
			}

		case "base64Encode":
			resultStr = base64.StdEncoding.EncodeToString([]byte(valStr))

		case "base64Decode":
			decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(valStr))
			if err != nil {
				return nil, fmt.Errorf("không thể giải mã Base64: %w", err)
			}
			resultStr = string(decoded)

		default:
			return nil, fmt.Errorf("thao tác '%s' không được hỗ trợ", action)
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"result":    resultStr,
				"action":    action,
				"algorithm": algorithm,
				"encoding":  encoding,
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}

