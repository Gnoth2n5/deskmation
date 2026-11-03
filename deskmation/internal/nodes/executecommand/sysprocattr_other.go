//go:build !windows

package executecommand

import "os/exec"

func setSysProcAttr(cmd *exec.Cmd) {}

