package core

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/nodes"
	"fmt"
	"strings"
	"testing"
)

func TestLinksSurviveSortAndSplit(t *testing.T) {
	wf := &model.Workflow{ID: "links", Nodes: []model.Node{
		{ID: "source", Name: "Source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [{json:{id:1,email:'first',children:[10,11]}},{json:{id:2,email:'second',children:[20]}}];`}},
		{ID: "sort", Type: "deskmation.itemLists", Parameters: map[string]interface{}{"operation": "sort", "sortField": "id", "sortOrder": "desc", "sortType": "number"}},
		{ID: "split", Type: "deskmation.itemLists", Parameters: map[string]interface{}{"operation": "splitOutItems", "fieldToSplitOut": "children"}},
		{ID: "result", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{email:$('Source').item.json.email, original:$node.Source.json.id, child:$json.value}};`}},
	}, Connections: model.Connections{"source": {"main": {{{Node: "sort"}}}}, "sort": {"main": {{{Node: "split"}}}}, "split": {"main": {{{Node: "result"}}}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" {
		t.Fatalf("Run: %+v %v", result, err)
	}
	if len(result.OutputData) != 3 {
		t.Fatalf("Output: %+v", result.OutputData)
	}
	for i, email := range []string{"second", "first", "first"} {
		if result.OutputData[i].JSON["email"] != email {
			t.Fatalf("Item %d used another source: %+v", i, result.OutputData[i])
		}
	}
}

func TestAggregateReportsAmbiguousItemLinks(t *testing.T) {
	wf := &model.Workflow{ID: "aggregate", Nodes: []model.Node{
		{ID: "source", Name: "Source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [1,2].map(id=>({json:{id}}));`}},
		{ID: "aggregate", Type: "deskmation.itemLists", Parameters: map[string]interface{}{"operation": "concatenateItems"}},
		{ID: "result", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{id:$('Source').item.json.id}};`}},
	}, Connections: model.Connections{"source": {"main": {{{Node: "aggregate"}}}}, "aggregate": {"main": {{{Node: "result"}}}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "error" || !strings.Contains(result.Error, "Multiple items") {
		t.Fatalf("Ambiguity: %+v %v", result, err)
	}
	wf.Nodes[2].Parameters["jsCode"] = `return {json:{id:$('Source').first().json.id,count:$('Source').all().length}};`
	result, err = NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" || fmt.Sprint(result.OutputData[0].JSON["count"]) != "2" {
		t.Fatalf("Explicit lookup: %+v %v", result, err)
	}
}

func TestLoopLinksKeepEarlierRunData(t *testing.T) {
	wf := batchWorkflow()
	wf.Nodes[0].Name = "Source"
	wf.Nodes[1].Parameters["batchSize"] = 1
	wf.Nodes[2] = model.Node{ID: "body", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$('Source').item.json.value}};`}}
	wf.Nodes[3] = model.Node{ID: "done", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{value:$('body').item.json.value, source:$('Source').item.json.value}};`}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" {
		t.Fatalf("Loop: %+v %v", result, err)
	}
	for i, item := range result.OutputData {
		if fmt.Sprint(item.JSON["value"]) != fmt.Sprint(i+1) || fmt.Sprint(item.JSON["source"]) != fmt.Sprint(i+1) {
			t.Fatalf("Loop output: %+v", result.OutputData)
		}
	}
}

func TestCodeIndexPairsSurviveReorder(t *testing.T) {
	wf := &model.Workflow{ID: "reorder", Nodes: []model.Node{
		{ID: "source", Name: "Source", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return [1,2].map(id=>({json:{id}}));`}},
		{ID: "reorder", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `return $input.all().map((item,index)=>({json:item.json,pairedItem:{item:index}})).reverse();`}},
		{ID: "result", Type: "deskmation.code", Parameters: map[string]interface{}{"mode": "eachItem", "jsCode": `return {json:{id:$('Source').item.json.id}};`}},
	}, Connections: model.Connections{"source": {"main": {{{Node: "reorder"}}}}, "reorder": {"main": {{{Node: "result"}}}}}}
	result, err := NewEngine(nodes.DefaultRegistry()).Execute(context.Background(), wf)
	if err != nil || result.Status != "success" {
		t.Fatalf("Code pairing: %v %s", err, result.Error)
	}
	if fmt.Sprint(result.OutputData[0].JSON["id"]) != "2" || fmt.Sprint(result.OutputData[1].JSON["id"]) != "1" {
		t.Fatal("Code paired reordered items by position")
	}
}
