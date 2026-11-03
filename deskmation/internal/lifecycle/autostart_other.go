//go:build !windows

package lifecycle

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func isAutoStartEnabled() bool {
	switch runtime.GOOS {
	case "linux":
		home, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		path := filepath.Join(home, ".config", "autostart", strings.ToLower(AppName)+".desktop")
		_, err = os.Stat(path)
		return err == nil

	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		path := filepath.Join(home, "Library", "LaunchAgents", "com."+strings.ToLower(AppName)+".plist")
		_, err = os.Stat(path)
		return err == nil

	default:
		return false
	}
}

func setAutoStart(enable bool) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("không xác định được file thực thi: %w", err)
	}
	exePath, _ = filepath.Abs(exePath)

	switch runtime.GOOS {
	case "linux":
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		autostartDir := filepath.Join(home, ".config", "autostart")
		desktopFile := filepath.Join(autostartDir, strings.ToLower(AppName)+".desktop")

		if enable {
			if err := os.MkdirAll(autostartDir, 0755); err != nil {
				return err
			}
			content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Version=1.0
Name=%s
Comment=Deskmation Workflow Automation Engine
Exec=%s
StartupNotify=false
Terminal=false
`, AppName, exePath)
			return os.WriteFile(desktopFile, []byte(content), 0644)
		}
		_ = os.Remove(desktopFile)
		return nil

	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		agentsDir := filepath.Join(home, "Library", "LaunchAgents")
		plistFile := filepath.Join(agentsDir, "com."+strings.ToLower(AppName)+".plist")

		if enable {
			if err := os.MkdirAll(agentsDir, 0755); err != nil {
				return err
			}
			content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.%s</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
</dict>
</plist>
`, strings.ToLower(AppName), exePath)
			return os.WriteFile(plistFile, []byte(content), 0644)
		}
		_ = os.Remove(plistFile)
		return nil

	default:
		return fmt.Errorf("hệ điều hành không hỗ trợ tự khởi động: %s", runtime.GOOS)
	}
}

