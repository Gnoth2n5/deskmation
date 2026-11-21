package expr

import (
	"deskmation/internal/model"
	"fmt"
	"testing"
)

func TestTypedExpressionAndMetadata(t *testing.T) {
	ctx := model.NewExecutionContext(&model.Workflow{ID: "wf", Name: "Demo", Settings: map[string]interface{}{"variables": map[string]interface{}{"multiplier": 3}}})
	ctx.ExecutionID = "exec"
	ctx.Manual = true
	ctx.ResumeURL = "http://localhost/resume/example"
	item := model.Item{JSON: map[string]interface{}{"value": 4}, Binary: map[string]model.BinaryData{"data": {FileName: "file.txt"}}}
	for expression, want := range map[string]string{
		`={{ $json.value * $vars.multiplier }}`:                                  "12",
		`{{ $workflow.id + ':' + $execution.id + ':' + $execution.mode }}`:       "wf:exec:manual",
		`{{ $binary.data.fileName }}`:                                            "file.txt",
		`{{ $input.item.json.value }}`:                                           "4",
		`{{ $now.toISO().length > 10 && $today.toMillis() <= $now.toMillis() }}`: "true",
	} {
		value, err := EvaluateValue(expression, item, []model.Item{item}, ctx)
		if err != nil || fmt.Sprint(value) != want {
			t.Fatalf("%s: %v %v", expression, value, err)
		}
	}
}
