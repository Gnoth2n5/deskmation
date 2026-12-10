package execution

import (
	"deskmation/internal/model"
	"fmt"
	"testing"
)

func TestWorkflowStaticDataPersistsAcrossExecutions(t *testing.T) {
	_, service := executionStore(t)
	wf := &model.Workflow{ID: "state", Nodes: []model.Node{{ID: "count", Type: "deskmation.code", Parameters: map[string]interface{}{"jsCode": `const data=$getWorkflowStaticData('global');data.count=(data.count||0)+1;return [{json:{count:data.count}}];`}}}}
	for want := 1; want <= 2; want++ {
		result, err := service.RunWorkflow(wf)
		if err != nil || result.Status != "success" || fmt.Sprint(result.NodeResults["count"].Data[0][0].JSON["count"]) != fmt.Sprint(want) {
			t.Fatalf("State run %d: %v %s", want, err, result.Error)
		}
	}
}
