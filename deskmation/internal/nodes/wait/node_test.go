package wait

import (
	"context"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestWaitNode_Execute(t *testing.T) {
	n := &WaitNode{}
	nodeDef := &model.Node{
		ID:   "wait_1",
		Type: "deskmation.wait",
		Parameters: map[string]interface{}{
			"amount": 10,
			"unit":   "milliseconds",
		},
	}

	input := []model.Item{
		{JSON: map[string]interface{}{"ok": true}},
	}

	start := time.Now()
	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
	if time.Since(start) < 10*time.Millisecond {
		t.Errorf("Wait completed too quickly: %v", time.Since(start))
	}
	if len(res) != 1 || len(res[0]) != 1 || res[0][0].JSON["ok"] != true {
		t.Errorf("Unexpected wait output: %+v", res)
	}
}

func TestWaitNode_Cancel(t *testing.T) {
	n := &WaitNode{}
	nodeDef := &model.Node{
		ID:   "wait_cancel",
		Type: "deskmation.wait",
		Parameters: map[string]interface{}{
			"amount": 10,
			"unit":   "seconds",
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	_, err := n.Execute(ctx, nil, nodeDef, nil)
	if err == nil {
		t.Fatalf("Expected cancellation error, got nil")
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Errorf("Cancellation took too long: %v", time.Since(start))
	}
}

