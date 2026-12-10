package expr

import (
	"deskmation/internal/model"
	"fmt"
	"github.com/dop251/goja"
	"reflect"
)

func itemValue(item model.Item) map[string]interface{} {
	json := item.JSON
	if json == nil {
		json = map[string]interface{}{}
	}
	return map[string]interface{}{"json": json, "binary": item.Binary, "pairedItem": item.PairedItem}
}

// Bind gives expressions and Code nodes the same data access methods.
func Bind(vm *goja.Runtime, current model.Item, all []model.Item, ctx *model.ExecutionContext) {
	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	fail := func(err error) goja.Value { panic(vm.NewGoError(err)) }
	value := func(item model.Item) goja.Value { return vm.ToValue(itemValue(item)) }
	values := func(items []model.Item) goja.Value {
		out := make([]map[string]interface{}, len(items))
		for i, item := range items {
			out[i] = itemValue(item)
		}
		return vm.ToValue(out)
	}
	_ = vm.Set("$json", itemValue(current)["json"])
	_ = vm.Set("$binary", current.Binary)
	index := 0
	for i, item := range all {
		if reflect.DeepEqual(item, current) {
			index = i
			break
		}
	}
	_ = vm.Set("$itemIndex", index)
	itemAt := func(call goja.FunctionCall) goja.Value {
		i := int(call.Argument(0).ToInteger())
		if i < 0 || i >= len(all) {
			return fail(fmt.Errorf("Input item %d is unavailable", i))
		}
		return value(all[i])
	}
	_ = vm.Set("$item", itemAt)
	input := vm.NewObject()
	_ = input.Set("all", func(call goja.FunctionCall) goja.Value {
		if ctx != nil && len(call.Arguments) > 0 {
			return values(ctx.GetNodeInput(ctx.CurrentNodeID, int(call.Argument(0).ToInteger())))
		}
		return values(all)
	})
	_ = input.Set("first", func(goja.FunctionCall) goja.Value {
		if len(all) > 0 {
			return value(all[0])
		}
		return value(current)
	})
	_ = input.Set("last", func(goja.FunctionCall) goja.Value {
		if len(all) > 0 {
			return value(all[len(all)-1])
		}
		return value(current)
	})
	inputItem := vm.ToValue(itemAt).ToObject(vm)
	_ = inputItem.Set("json", itemValue(current)["json"])
	_ = inputItem.Set("binary", current.Binary)
	_ = inputItem.Set("pairedItem", current.PairedItem)
	_ = input.Set("item", inputItem)
	_ = vm.Set("$input", input)
	_ = vm.Set("$getWorkflowStaticData", func(call goja.FunctionCall) goja.Value {
		if ctx == nil {
			return fail(fmt.Errorf("Workflow state is unavailable"))
		}
		scope := call.Argument(0).String()
		key := "global"
		if scope == "node" {
			key = "node:" + ctx.CurrentNodeID
		} else if scope != "global" {
			return fail(fmt.Errorf("Use global or node workflow state"))
		}
		data, ok := ctx.StaticData[key].(map[string]interface{})
		if !ok {
			data = map[string]interface{}{}
			ctx.StaticData[key] = data
		}
		return vm.ToValue(data)
	})

	lookup := func(name string) (string, error) {
		if ctx != nil && ctx.Workflow != nil {
			for _, n := range ctx.Workflow.Nodes {
				if n.ID == name {
					return n.ID, nil
				}
			}
			found := ""
			for _, n := range ctx.Workflow.Nodes {
				if n.Name == name {
					if found != "" {
						return "", fmt.Errorf("Multiple nodes have the name %q. Use a node ID or give the nodes unique names", name)
					}
					found = n.ID
				}
			}
			if found != "" {
				return found, nil
			}
		}
		return "", fmt.Errorf("Node %q does not exist", name)
	}
	accessor := func(name string) goja.Value {
		id, err := lookup(name)
		if err != nil {
			return fail(err)
		}
		obj := vm.NewObject()
		_ = obj.Set("all", func(call goja.FunctionCall) goja.Value {
			port, run := 0, -1
			if len(call.Arguments) > 0 {
				port = int(call.Argument(0).ToInteger())
			}
			if len(call.Arguments) > 1 {
				run = int(call.Argument(1).ToInteger())
			}
			return values(ctx.GetRunOutput(id, port, run))
		})
		for _, method := range []string{"first", "last"} {
			method := method
			_ = obj.Set(method, func(call goja.FunctionCall) goja.Value {
				port, run := 0, -1
				if len(call.Arguments) > 0 {
					port = int(call.Argument(0).ToInteger())
				}
				if len(call.Arguments) > 1 {
					run = int(call.Argument(1).ToInteger())
				}
				items := ctx.GetRunOutput(id, port, run)
				if len(items) == 0 {
					return fail(fmt.Errorf("Node %q has no output at this port and run", name))
				}
				i := 0
				if method == "last" {
					i = len(items) - 1
				}
				return value(items[i])
			})
		}
		linked := func(item model.Item) goja.Value {
			found, err := ctx.LinkedItem(item, id)
			if err != nil {
				return fail(err)
			}
			return value(found)
		}
		_ = obj.DefineAccessorProperty("item", vm.ToValue(func(goja.FunctionCall) goja.Value { return linked(current) }), goja.Undefined(), goja.FLAG_FALSE, goja.FLAG_TRUE)
		_ = obj.Set("itemMatching", func(call goja.FunctionCall) goja.Value {
			i := int(call.Argument(0).ToInteger())
			if i < 0 || i >= len(all) {
				return fail(fmt.Errorf("Input item %d is unavailable", i))
			}
			return linked(all[i])
		})
		_ = obj.Set("isExecuted", ctx.HasNodeOutput(id))
		return obj
	}
	_ = vm.Set("$", func(call goja.FunctionCall) goja.Value { return accessor(call.Argument(0).String()) })
	node := vm.NewObject()
	if ctx != nil && ctx.Workflow != nil {
		for _, n := range ctx.Workflow.Nodes {
			n := n
			legacy := vm.NewObject()
			for _, field := range []string{"json", "binary"} {
				field := field
				_ = legacy.DefineAccessorProperty(field, vm.ToValue(func(goja.FunctionCall) goja.Value {
					if !ctx.HasNodeOutput(n.ID) {
						return vm.ToValue(map[string]interface{}{})
					}
					item, err := ctx.LinkedItem(current, n.ID)
					if err != nil {
						return fail(err)
					}
					return vm.ToValue(itemValue(item)[field])
				}), goja.Undefined(), goja.FLAG_FALSE, goja.FLAG_TRUE)
			}
			_ = node.Set(n.Name, legacy)
			_ = node.Set(n.ID, legacy)
		}
		_ = vm.Set("$workflow", map[string]interface{}{"id": ctx.Workflow.ID, "name": ctx.Workflow.Name, "active": ctx.Workflow.Active})
		vars, _ := ctx.Workflow.Settings["variables"].(map[string]interface{})
		if vars == nil {
			vars = map[string]interface{}{}
		}
		_ = vm.Set("$vars", vars)
	} else {
		_ = vm.Set("$workflow", map[string]interface{}{})
		_ = vm.Set("$vars", map[string]interface{}{})
	}
	_ = vm.Set("$node", node)
	metadata := map[string]interface{}{"id": "", "mode": "manual", "resumeUrl": ""}
	if ctx != nil {
		metadata["id"] = ctx.ExecutionID
		metadata["resumeUrl"] = ctx.ResumeURL
		if !ctx.Manual {
			metadata["mode"] = "trigger"
		}
	}
	_ = vm.Set("$execution", metadata)
	_, _ = vm.RunString(`Date.prototype.toISO = Date.prototype.toISOString; Date.prototype.toMillis = Date.prototype.getTime;
var $now = new Date(); $now.iso = $now.toISOString(); $now.unixMs = $now.getTime(); $now.unix = Math.floor($now.unixMs/1000);
$now.year=$now.getFullYear(); $now.month=$now.getMonth()+1; $now.day=$now.getDate(); $now.hour=$now.getHours(); $now.minute=$now.getMinutes(); $now.second=$now.getSeconds();
var $today = new Date($now); $today.setHours(0,0,0,0);`)
}
