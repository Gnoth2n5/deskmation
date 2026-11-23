package crypto

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	nodeutil "deskmation/internal/node"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

var hashAlgorithms = map[string]func() hash.Hash{
	"md5":    md5.New,
	"sha1":   sha1.New,
	"sha256": sha256.New,
	"sha512": sha512.New,
}

func getHasher(algorithm string) (func() hash.Hash, error) {
	if fn, ok := hashAlgorithms[strings.ToLower(algorithm)]; ok {
		return fn, nil
	}
	return nil, fmt.Errorf("Operation '%s' is not supported", algorithm)
}

// Execute thực hiện các thao tác crypto
func (n *CryptoNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	action, _ := node.Parameters["action"].(string)
	useBinary, _ := node.Parameters["binaryData"].(bool)
	if useBinary && action != "hash" && action != "hmac" {
		return nil, fmt.Errorf("Binary input requires Hash or HMAC. Select text input for Base64.")
	}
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
		var secretStr, valStr string
		var err error
		if action == "hmac" {
			secretStr, err = expr.EvaluateString(rawSecret, item, itemsToProcess, execCtx)
			if err != nil {
				return nil, err
			}
		}
		if !useBinary {
			valStr, err = expr.EvaluateString(rawVal, item, itemsToProcess, execCtx)
			if err != nil {
				return nil, err
			}
		}
		if useBinary {
			field, _ := node.Parameters["binaryProperty"].(string)
			if field == "" {
				field = "data"
			}
			file, err := os.Open(item.Binary[field].FilePath)
			if err != nil {
				return nil, err
			}
			hasher, err := getHasher(algorithm)
			if err != nil {
				file.Close()
				return nil, err
			}
			digest := hasher()
			if action == "hmac" {
				digest = hmac.New(hasher, []byte(secretStr))
			}
			_, err = nodeutil.CopyContext(ctx, digest, file)
			file.Close()
			if err != nil {
				return nil, err
			}
			value := hex.EncodeToString(digest.Sum(nil))
			if encoding == "base64" {
				value = base64.StdEncoding.EncodeToString(digest.Sum(nil))
			}
			fieldOut, _ := node.Parameters["outputField"].(string)
			if fieldOut == "" {
				fieldOut = "result"
			}
			data := map[string]interface{}{}
			if keep, _ := node.Parameters["keepInput"].(bool); keep {
				for key, value := range item.JSON {
					data[key] = value
				}
			}
			data[fieldOut] = value
			outputItems = append(outputItems, model.Item{JSON: data, Binary: item.Binary})
			continue
		}

		var resultStr string

		switch action {
		case "hash", "hmac":
			hasherFunc, err := getHasher(algorithm)
			if err != nil {
				return nil, err
			}

			var h hash.Hash
			if action == "hmac" {
				h = hmac.New(hasherFunc, []byte(secretStr))
			} else {
				h = hasherFunc()
			}

			h.Write([]byte(valStr))
			sum := h.Sum(nil)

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
				return nil, fmt.Errorf("Crypto operation failed: %w", err)
			}
			resultStr = string(decoded)

		default:
			return nil, fmt.Errorf("Operation '%s' is not supported", action)
		}

		data := map[string]interface{}{"action": action, "algorithm": algorithm, "encoding": encoding}
		if keep, _ := node.Parameters["keepInput"].(bool); keep {
			for key, value := range item.JSON {
				data[key] = value
			}
		}
		outputField, _ := node.Parameters["outputField"].(string)
		if outputField == "" {
			outputField = "result"
		}
		data[outputField] = resultStr
		outputItems = append(outputItems, model.Item{JSON: data, Binary: item.Binary})
	}

	return [][]model.Item{outputItems}, nil
}
