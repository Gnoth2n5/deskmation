package htmlextract

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestHTMLExtract_Basic(t *testing.T) {
	n := &HTMLExtractNode{}
	htmlContent := `
		<html>
			<head><title>My Page</title></head>
			<body>
				<h1 class="main-title">Hello World</h1>
				<a href="https://deskmation.app" class="cta">Download</a>
				<ul class="items">
					<li>Apple</li>
					<li>Banana</li>
					<li>Cherry</li>
				</ul>
			</body>
		</html>
	`

	nodeDef := &model.Node{
		ID:   "extract_1",
		Type: "deskmation.htmlExtract",
		Parameters: map[string]interface{}{
			"source": htmlContent,
			"extractionValues": []interface{}{
				map[string]interface{}{
					"key":         "heading",
					"cssSelector": "h1.main-title",
					"attribute":   "text",
				},
				map[string]interface{}{
					"key":         "link",
					"cssSelector": "a.cta",
					"attribute":   "href",
				},
				map[string]interface{}{
					"key":         "fruits",
					"cssSelector": "ul.items li",
					"attribute":   "text",
					"returnAll":   true,
				},
			},
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 output item, got %+v", res)
	}

	out := res[0][0].JSON
	if out["heading"] != "Hello World" {
		t.Errorf("Expected 'Hello World', got %v", out["heading"])
	}
	if out["link"] != "https://deskmation.app" {
		t.Errorf("Expected 'https://deskmation.app', got %v", out["link"])
	}

	fruits, ok := out["fruits"].([]string)
	if !ok || len(fruits) != 3 || fruits[1] != "Banana" {
		t.Errorf("Expected 3 fruits with Banana, got %v", out["fruits"])
	}
}

