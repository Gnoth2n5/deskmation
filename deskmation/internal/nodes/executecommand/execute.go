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
	nodePkg "deskmation/internal/node"
)

// Execute thực thi câu lệnh shell
func (n *ExecuteCommandNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	rawCmd, _ := node.Parameters["command"].(string)
	shell, _ := node.Parameters["shell"].(string)
	rawCwd, _ := node.Parameters["cwd"].(string)
	timeoutSec := nodePkg.ToInt(node.Parameters["timeout"], 60)
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	continueOnError, _ := node.Parameters["continueOnError"].(bool)

	// Static shell selection extracted outside the loop
	var execName string
	var flagArgs []string

	switch shell {
	case "bash":
		execName = "bash"
		flagArgs = []string{"-c"}
	case "sh":
		execName = "sh"
		flagArgs = []string{"-c"}
	case "cmd":
		execName = "cmd.exe"
		flagArgs = []string{"/C"}
	case "powershell":
		execName = "powershell"
		flagArgs = []string{"-NoProfile", "-NonInteractive", "-Command"}
	default:
		if runtime.GOOS == "windows" {
			execName = "cmd.exe"
			flagArgs = []string{"/C"}
		} else {
			execName = "sh"
			flagArgs = []string{"-c"}
		}
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		cmdStr, err := expr.EvaluateString(rawCmd, item, itemsToProcess, execCtx)
		if err != nil {
			return nil, err
		}
		cmdStr = strings.TrimSpace(cmdStr)
		if cmdStr == "" {
			return nil, fmt.Errorf("Command is required")
		}

		cwdStr, err := expr.EvaluateString(rawCwd, item, itemsToProcess, execCtx)
		if err != nil {
			return nil, err
		}
		cwdStr = strings.TrimSpace(cwdStr)

		execArgs := append(append([]string(nil), flagArgs...), cmdStr)

		cmdCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)

		cmd := exec.CommandContext(cmdCtx, execName, execArgs...)
		cmd.WaitDelay = time.Second
		setSysProcAttr(cmd)
		if cwdStr != "" {
			cmd.Dir = cwdStr
		}

		stdoutBuf := limitedBuffer{limit: 1 << 20}
		stderrBuf := limitedBuffer{limit: 1 << 20}
		cmd.Stdout = &stdoutBuf
		cmd.Stderr = &stderrBuf

		startTime := time.Now()
		err = cmd.Run()
		contextError := cmdCtx.Err()
		cancel()
		durationMs := time.Since(startTime).Milliseconds()

		exitCode := 0
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				exitCode = -1
			}

		}

		outputItems = append(outputItems, model.Item{
			JSON: map[string]interface{}{
				"exitCode":        exitCode,
				"stdout":          stdoutBuf.String(),
				"stderr":          stderrBuf.String(),
				"executionTime":   durationMs,
				"stdoutTruncated": stdoutBuf.truncated,
				"stderrTruncated": stderrBuf.truncated,
			},
		})
		if contextError != nil {
			return [][]model.Item{outputItems}, contextError
		}
		if err != nil && !continueOnError {
			return [][]model.Item{outputItems}, fmt.Errorf("Command failed with exit code %d: %w", exitCode, err)
		}
	}

	return [][]model.Item{outputItems}, nil
}

type limitedBuffer struct {
	bytes.Buffer
	limit     int
	truncated bool
}

func (buffer *limitedBuffer) Write(value []byte) (int, error) {
	count := len(value)
	remaining := max(0, buffer.limit-buffer.Len())
	if len(value) > remaining {
		value = value[:remaining]
		buffer.truncated = true
	}
	_, err := buffer.Buffer.Write(value)
	return count, err
}
