package htmlextract

import (
	"bytes"
	"context"
	nodeutil "deskmation/internal/node"
	"fmt"
	"io"
	"os"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	"github.com/PuerkitoBio/goquery"
)

type extractRule struct {
	key         string
	cssSelector string
	attribute   string
	returnAll   bool
}

// Execute thực hiện bóc tách HTML
func (n *HTMLExtractNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	rawSource, _ := node.Parameters["source"].(string)

	var rules []extractRule
	if rawRules, ok := node.Parameters["extractionValues"].([]interface{}); ok && len(rawRules) > 0 {
		for _, rRaw := range rawRules {
			if rMap, ok := rRaw.(map[string]interface{}); ok {
				k, _ := rMap["key"].(string)
				sel, _ := rMap["cssSelector"].(string)
				attr, _ := rMap["attribute"].(string)
				retAll, _ := rMap["returnAll"].(bool)
				if attr == "custom" {
					attr, _ = rMap["customAttribute"].(string)
				}
				if attr == "" {
					attr = "text"
				}
				if k != "" && sel != "" {
					rules = append(rules, extractRule{key: k, cssSelector: sel, attribute: attr, returnAll: retAll})
				}
			}
		}
	}

	if len(rules) == 0 {
		k, _ := node.Parameters["key"].(string)
		if k == "" {
			k = "result"
		}
		sel, _ := node.Parameters["cssSelector"].(string)
		attr, _ := node.Parameters["attribute"].(string)
		if attr == "" {
			attr = "text"
		}
		retAll, _ := node.Parameters["returnAll"].(bool)
		if sel != "" {
			rules = append(rules, extractRule{key: k, cssSelector: sel, attribute: attr, returnAll: retAll})
		}
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("Add at least one CSS selector")
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		mode, _ := node.Parameters["sourceMode"].(string)
		var sourceHTML string
		if mode == "" || mode == "expression" {
			value, err := expr.EvaluateString(rawSource, item, itemsToProcess, execCtx)
			if err != nil {
				return nil, err
			}
			sourceHTML = strings.TrimSpace(value)
		}
		if mode == "json" {
			field, _ := node.Parameters["dataProperty"].(string)
			if field == "" {
				field = "data"
			}
			sourceHTML, _ = expr.ExtractField(item.JSON, field).(string)
		}
		if mode == "binary" {
			field, _ := node.Parameters["binaryProperty"].(string)
			if field == "" {
				field = "data"
			}
			file, err := os.Open(item.Binary[field].FilePath)
			if err != nil {
				return nil, err
			}
			var buffer bytes.Buffer
			size, err := nodeutil.CopyContext(ctx, &buffer, io.LimitReader(file, (32<<20)+1))
			file.Close()
			if err != nil {
				return nil, err
			}
			if size > 32<<20 {
				return nil, fmt.Errorf("HTML file exceeds the 32 MiB limit")
			}
			sourceHTML = buffer.String()
		}

		// Fallback check common fields if empty
		if sourceHTML == "" {
			for _, field := range []string{"data", "content", "body", "html"} {
				if v, ok := item.JSON[field].(string); ok && strings.TrimSpace(v) != "" {
					sourceHTML = strings.TrimSpace(v)
					break
				}
			}
		}

		if sourceHTML == "" {
			return nil, fmt.Errorf("source is required")
		}

		doc, err := goquery.NewDocumentFromReader(strings.NewReader(sourceHTML))
		if err != nil {
			return nil, fmt.Errorf("Htmlextract operation failed: %w", err)
		}

		extractedMap := make(map[string]interface{})
		for k, v := range item.JSON {
			extractedMap[k] = v
		}

		for _, r := range rules {
			selection := doc.Find(r.cssSelector)
			if selection.Length() == 0 {
				if missing, _ := node.Parameters["missingMatch"].(string); missing == "error" {
					return nil, fmt.Errorf("Selector %q did not match any elements", r.cssSelector)
				}
			}
			trim := true
			if value, exists := node.Parameters["trimValues"].(bool); exists {
				trim = value
			}

			if r.returnAll {
				matches := []string{}
				selection.Each(func(i int, s *goquery.Selection) {
					matches = append(matches, extractSelectionValue(s, r.attribute, trim))
				})
				extractedMap[r.key] = matches
			} else {
				if selection.Length() > 0 {
					extractedMap[r.key] = extractSelectionValue(selection.First(), r.attribute, trim)
				} else {
					extractedMap[r.key] = ""
				}
			}
		}

		outputItems = append(outputItems, model.Item{
			JSON:   extractedMap,
			Binary: item.Binary,
		})
	}

	return [][]model.Item{outputItems}, nil
}

func extractSelectionValue(selection *goquery.Selection, attribute string, trim bool) string {
	value := ""
	switch strings.ToLower(attribute) {
	case "text":
		value = selection.Text()
	case "html":
		value, _ = selection.Html()
	default:
		value, _ = selection.Attr(attribute)
	}
	if trim {
		value = strings.TrimSpace(value)
	}
	return value
}
