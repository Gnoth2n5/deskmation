package lifecycle

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAutoStartLifecycle(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Testing on Linux platform only")
	}

	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	desktopFile := filepath.Join(configDir, "autostart", strings.ToLower(AppName)+".desktop")

	if IsAutoStartEnabled() {
		t.Fatalf("Expected autostart to be disabled initially")
	}

	// Enable autostart
	if err := SetAutoStart(true); err != nil {
		t.Fatalf("SetAutoStart(true) failed: %v", err)
	}

	if !IsAutoStartEnabled() {
		t.Fatalf("Expected autostart to be enabled after SetAutoStart(true)")
	}
	if _, err := os.Stat(desktopFile); err != nil {
		t.Fatalf("Autostart must use the test folder: %v", err)
	}

	// Disable autostart
	if err := SetAutoStart(false); err != nil {
		t.Fatalf("SetAutoStart(false) failed: %v", err)
	}

	if IsAutoStartEnabled() {
		t.Fatalf("Expected autostart to be disabled after SetAutoStart(false)")
	}
}
