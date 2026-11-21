package desktopnotification

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestDesktopNotification_Execute(t *testing.T) {
	n := &DesktopNotificationNode{}

	// Mock notifyFn
	var capturedTitle, capturedMsg string
	var capturedSound bool
	originalNotify := notifyFn
	defer func() { notifyFn = originalNotify }()

	notifyFn = func(title, message string, sound bool) error {
		capturedTitle = title
		capturedMsg = message
		capturedSound = sound
		return nil
	}

	nodeDef := &model.Node{
		ID:   "notify_1",
		Type: "deskmation.desktopNotification",
		Parameters: map[string]interface{}{
			"title":   "Alert for {{ $json.user }}",
			"message": "Task status: {{ $json.status }}",
			"sound":   true,
		},
	}

	input := []model.Item{
		{
			JSON: map[string]interface{}{
				"user":   "Admin",
				"status": "completed",
			},
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if capturedTitle != "Alert for Admin" {
		t.Errorf("Expected 'Alert for Admin', got %q", capturedTitle)
	}
	if capturedMsg != "Task status: completed" {
		t.Errorf("Expected 'Task status: completed', got %q", capturedMsg)
	}
	if !capturedSound {
		t.Errorf("Expected sound to be true")
	}

	out := res[0][0].JSON
	if out["success"] != true || out["notificationSent"] != true {
		t.Errorf("Unexpected output JSON: %+v", out)
	}
}

