package desktopnotification

import (
	"context"
	"deskmation/internal/model"
	"fmt"
	"testing"
)

func TestNotificationReportsFailure(t *testing.T) {
	original := notifyFn
	t.Cleanup(func() { notifyFn = original })
	notifyFn = func(string, string, bool) error { return fmt.Errorf("notification service is unavailable") }
	_, err := (&DesktopNotificationNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"message": "Test message"}}, nil)
	if err == nil {
		t.Fatal("native failure must return an error")
	}
}
