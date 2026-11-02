package executecommand

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func toInt(v interface{}, defaultVal int) int {
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	case int64:
		return int(val)
	default:
		return defaultVal
	}
}

// Execute thực thi câu lệnh shell
func (n *ExecuteCommandNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	rawCmd, _ := node.Parameters["command"].(string)
	shell, _ := node.Parameters["shell"].(string)
	rawCwd, _ := node.Parameters["cwd"].(string)
	timeoutSec := toInt(node.Parameters["timeout"], 60)
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	continueOnError, _ := node.Parameters["continueOnError"].(bool)

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		cmdStr, _ := expr.EvaluateString(rawCmd, item, itemsToProcess, execCtx)
		cmdStr = strings.TrimSpace(cmdStr)
		if cmdStr == "" {
			return nil, fmt.Errorf("câu lệnh thực thi không được để trống")
		}

		cwdStr, _ := expr.EvaluateString(rawCwd, item, itemsToProcess, execCtx)
		cwdStr = strings.TrimSpace(cwdStr)

		var execName string
		var execArgs []string

		switch shell {
		case "bash":
			execName = "bash"
			execArgs = []string{"-c", cmdStr}
		case "sh":
			execName = "sh"
			execArgs = []string{"-c", cmdStr}
		case "cmd":
			execName = "cmd.exe"
			execArgs = []string{"/C", cmdStr}
		case "powershell":
			execName = "powershell"
			execArgs = []string{"-NoProfile", "-NonInteractive", "-Command", cmdStr}
		default:
			if runtime.GOOS == "windows" {
				execName = "cmd.exe"
				execArgs = []string{"/C", cmdStr}
			} else {
				execName = "sh"
				execArgs = []string{"-c", cmdStr}
			}
		}

		cmdCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
		defer cancel()

		cmd := exec.CommandContext(cmdCtx, execName, execArgs...)
		if cwdStr != "" {
			cmd.Dir = cwdStr
		}

		var stdoutBuf, stderrBuf bytes.Buffer
		cmd.Stdout = &stdoutBuf
		cmd.Stderr = &stderrBuf

		startTime := time.Now()
		err := cmd.Run()
		durationMs := time.Since(startTime).Milliseconds()

		exitCode := 0
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				exitCode = -1
			}

			if !continueOnError {
				return nil, fmt.Errorf("câu lệnh thất bại (exit code %d): %s (lỗi: %v)", exitCode, stderrBuf.String(), err)
			}
		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"exitCode":      exitCode,
				"stdout":        stdoutBuf.String(),
				"stderr":        stderrBuf.String(),
				"executionTime": durationMs,
			},
		})
	}

	return [][]model.Item{outputItems}, nil
}

