package htmlextract

import (
	"context"
	"fmt"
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
		return nil, fmt.Errorf("cần chỉ định ít nhất một bộ chọn CSS (cssSelector)")
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		sourceHTML, _ := expr.EvaluateString(rawSource, item, itemsToProcess, execCtx)
		sourceHTML = strings.TrimSpace(sourceHTML)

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
			return nil, fmt.Errorf("nguồn HTML (source) không được để trống")
		}

		doc, err := goquery.NewDocumentFromReader(strings.NewReader(sourceHTML))
		if err != nil {
			return nil, fmt.Errorf("lỗi phân tích cú pháp HTML: %w", err)
		}

		extractedMap := make(map[string]interface{})
		for k, v := range item.JSON {
			extractedMap[k] = v
		}

		for _, r := range rules {
			selection := doc.Find(r.cssSelector)

			if r.returnAll {
				var matches []string
				selection.Each(func(i int, s *goquery.Selection) {
					matches = append(matches, extractSelectionValue(s, r.attribute))
				})
				extractedMap[r.key] = matches
			} else {
				if selection.Length() > 0 {
					extractedMap[r.key] = extractSelectionValue(selection.First(), r.attribute)
				} else {
					extractedMap[r.key] = ""
				}
			}
		}

		outputItems = append(outputItems, model.Item{
			JSON: extractedMap,
		})
	}

	return [][]model.Item{outputItems}, nil
}

func extractSelectionValue(s *goquery.Selection, attr string) string {
	switch strings.ToLower(attr) {
	case "text":
		return strings.TrimSpace(s.Text())
	case "html":
		h, _ := s.Html()
		return strings.TrimSpace(h)
	default:
		val, _ := s.Attr(attr)
		return strings.TrimSpace(val)
	}
}

