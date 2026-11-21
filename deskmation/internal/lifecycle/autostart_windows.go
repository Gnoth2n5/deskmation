//go:build windows

package lifecycle

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`

func isAutoStartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()

	_, _, err = k.GetStringValue(AppName)
	return err == nil
}

func setAutoStart(enable bool) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("Cannot locate the application executable: %w", err)
	}
	exePath, _ = filepath.Abs(exePath)

	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("Lifecycle operation failed: %w", err)
	}
	defer k.Close()

	if enable {
		if err := k.SetStringValue(AppName, exePath); err != nil {
			return fmt.Errorf("Lifecycle operation failed: %w", err)
		}
	} else {
		_ = k.DeleteValue(AppName)
	}
	return nil
}

