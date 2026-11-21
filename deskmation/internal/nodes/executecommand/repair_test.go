package executecommand

import (
	"context"
	"runtime"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestCommandFailureKeepsOutput(t *testing.T) {
	command := "echo output; echo issue >&2; exit 2"
	if runtime.GOOS == "windows" {
		command = "echo output & echo issue 1>&2 & exit /b 2"
	}
	result, err := (&ExecuteCommandNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"command": command}}, nil)
	if err == nil || len(result) != 1 || len(result[0]) != 1 {
		t.Fatalf("failure must retain output: %+v, %v", result, err)
	}
	if result[0][0].JSON["stdout"] == "" || result[0][0].JSON["stderr"] == "" {
		t.Fatalf("missing command output: %+v", result)
	}
}

func TestCommandCancellationEndsChildren(t *testing.T) {
	command := "sleep 2"
	if runtime.GOOS == "windows" {
		command = "ping -n 10 127.0.0.1 >nul"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := (&ExecuteCommandNode{}).Execute(ctx, nil, &model.Node{Parameters: map[string]interface{}{"command": command}}, nil)
	if err == nil || time.Since(start) > time.Second {
		t.Fatalf("cancellation did not stop the command promptly: %s, %v", time.Since(start), err)
	}
}
