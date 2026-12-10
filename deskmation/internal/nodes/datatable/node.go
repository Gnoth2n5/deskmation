package datatable

import (
	"context"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
)

func init() { node.Register(&DataTableNode{}) }

type DataTableNode struct{}

func (*DataTableNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.dataTable", Name: "Data Table", Category: "action", Icon: "Table", Description: "Read and store typed rows in local data tables", Outputs: []string{"main"}, Properties: []model.PropertyDefinition{
		{Name: "tableId", DisplayName: "Data table", Type: "dataTable", Required: true},
		{Name: "operation", DisplayName: "Operation", Type: "options", Default: "get", Options: []model.PropertyOption{{Name: "Get", Value: "get"}, {Name: "Insert", Value: "insert"}, {Name: "Update", Value: "update"}, {Name: "Upsert", Value: "upsert"}, {Name: "Delete", Value: "delete"}}},
		{Name: "rowId", DisplayName: "Row ID", Type: "string"}, {Name: "filter", DisplayName: "Filter", Type: "json", Default: "{}"}, {Name: "values", DisplayName: "Values", Type: "json", Default: "{}", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"insert", "update", "upsert"}}}}, {Name: "limit", DisplayName: "Row limit", Type: "number", Default: 100, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"operation": {"get"}}}},
	}}
}
func (*DataTableNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	if execution == nil || execution.DataTable == nil {
		return nil, fmt.Errorf("Data table storage is unavailable")
	}
	items := input
	if len(items) == 0 {
		items = []model.Item{{JSON: map[string]interface{}{}}}
	}
	out := []model.Item{}
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		request := model.DataTableRequest{}
		request.TableID, _ = current.Parameters["tableId"].(string)
		request.Operation, _ = current.Parameters["operation"].(string)
		if request.Operation == "" {
			request.Operation = "get"
		}
		request.RowID, _ = current.Parameters["rowId"].(string)
		request.Limit = node.ToInt(current.Parameters["limit"], 100)
		var err error
		request.TableID, err = expr.EvaluateString(request.TableID, item, input, execution)
		if err != nil {
			return nil, err
		}
		request.RowID, err = expr.EvaluateString(request.RowID, item, input, execution)
		if err != nil {
			return nil, err
		}
		for _, name := range []string{"filter", "values"} {
			if name == "values" && request.Operation != "insert" && request.Operation != "update" && request.Operation != "upsert" {
				continue
			}
			value, err := node.ResolveJSON(current.Parameters[name], item, input, execution)
			if err != nil {
				return nil, err
			}
			data, ok := value.(map[string]interface{})
			if value == nil {
				data = map[string]interface{}{}
				ok = true
			}
			if !ok {
				return nil, fmt.Errorf("%s must contain an object", name)
			}
			if name == "filter" {
				request.Filter = data
			} else {
				request.Values = data
			}
		}
		rows, err := execution.DataTable(request)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			values := map[string]interface{}{"id": row.ID}
			for k, v := range row.Values {
				values[k] = v
			}
			out = append(out, model.WithPair(model.Item{JSON: values}, item))
		}
	}
	return [][]model.Item{out}, nil
}
