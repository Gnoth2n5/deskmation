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

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Failed to get home dir: %v", err)
	}

	desktopFile := filepath.Join(home, ".config", "autostart", strings.ToLower(AppName)+".desktop")

	// Ensure clean state
	_ = os.Remove(desktopFile)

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

	// Disable autostart
	if err := SetAutoStart(false); err != nil {
		t.Fatalf("SetAutoStart(false) failed: %v", err)
	}

	if IsAutoStartEnabled() {
		t.Fatalf("Expected autostart to be disabled after SetAutoStart(false)")
	}
}
