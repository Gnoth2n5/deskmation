//go:build !windows

package extractpdf

import "os/exec"

func hideWorkerWindow(command *exec.Cmd) {}
