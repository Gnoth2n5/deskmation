//go:build windows

package extractpdf

import (
	"os/exec"
	"syscall"
)

func hideWorkerWindow(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
