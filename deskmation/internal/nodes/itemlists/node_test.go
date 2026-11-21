package itemlists

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestItemLists_SplitOutItems(t *testing.T) {
	n := &ItemListsNode{}
	nodeDef := &model.Node{
		ID:   "split_1",
		Type: "deskmation.itemLists",
		Parameters: map[string]interface{}{
			"operation":        "splitOutItems",
			"fieldToSplitOut": "orders",
		},
	}

	input := []model.Item{
		{
			JSON: map[string]interface{}{
				"user": "Alice",
				"orders": []interface{}{
					map[string]interface{}{"id": 101, "item": "Book"},
					map[string]interface{}{"id": 102, "item": "Pen"},
				},
			},
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("SplitOut failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(res[0]))
	}

	if res[0][0].JSON["id"] != 101 || res[0][1].JSON["id"] != 102 {
		t.Errorf("Unexpected split items: %+v", res[0])
	}
}

func TestItemLists_Concatenate(t *testing.T) {
	n := &ItemListsNode{}
	nodeDef := &model.Node{
		ID:   "concat_1",
		Type: "deskmation.itemLists",
		Parameters: map[string]interface{}{
			"operation":        "concatenateItems",
			"destinationField": "allRows",
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"id": 1}},
		{JSON: map[string]interface{}{"id": 2}},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("Concatenate failed: %v", err)
	}

	if len(res) != 1 || len(res[0]) != 1 {
		t.Fatalf("Expected 1 aggregated item, got %d", len(res[0]))
	}

	list, ok := res[0][0].JSON["allRows"].([]interface{})
	if !ok || len(list) != 2 {
		t.Errorf("Expected 2 rows in allRows, got %+v", res[0][0].JSON)
	}
}

func TestItemLists_Sort(t *testing.T) {
	n := &ItemListsNode{}
	nodeDef := &model.Node{
		ID:   "sort_1",
		Type: "deskmation.itemLists",
		Parameters: map[string]interface{}{
			"operation": "sort",
			"sortField": "price",
			"sortOrder": "desc",
			"sortType":  "number",
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"item": "A", "price": 10}},
		{JSON: map[string]interface{}{"item": "B", "price": 50}},
		{JSON: map[string]interface{}{"item": "C", "price": 25}},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("Sort failed: %v", err)
	}

	if res[0][0].JSON["item"] != "B" || res[0][1].JSON["item"] != "C" || res[0][2].JSON["item"] != "A" {
		t.Errorf("Unexpected sorted order: %+v", res[0])
	}
}

func TestItemLists_LimitAndDeduplicate(t *testing.T) {
	n := &ItemListsNode{}

	// Limit first 2
	limitDef := &model.Node{
		ID:   "limit_1",
		Type: "deskmation.itemLists",
		Parameters: map[string]interface{}{
			"operation": "limit",
			"maxItems":  2,
			"keep":      "first",
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"id": 1, "email": "a@test.com"}},
		{JSON: map[string]interface{}{"id": 2, "email": "a@test.com"}},
		{JSON: map[string]interface{}{"id": 3, "email": "b@test.com"}},
	}

	res, err := n.Execute(context.Background(), nil, limitDef, input)
	if err != nil {
		t.Fatalf("Limit failed: %v", err)
	}
	if len(res[0]) != 2 || res[0][1].JSON["id"] != 2 {
		t.Errorf("Unexpected limit items: %+v", res[0])
	}

	// Deduplicate by email
	dedupDef := &model.Node{
		ID:   "dedup_1",
		Type: "deskmation.itemLists",
		Parameters: map[string]interface{}{
			"operation":    "removeDuplicates",
			"compareField": "email",
		},
	}
	res2, err := n.Execute(context.Background(), nil, dedupDef, input)
	if err != nil {
		t.Fatalf("Dedup failed: %v", err)
	}
	if len(res2[0]) != 2 || res2[0][0].JSON["id"] != 1 || res2[0][1].JSON["id"] != 3 {
		t.Errorf("Expected 2 deduplicated items (id 1 and 3), got %+v", res2[0])
	}
}

