package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func TestNotificationRequiresRuntimeAndInitialization(t *testing.T) {
	if err := (&App{}).Notify("Test", "Message"); err == nil {
		t.Fatal("A missing runtime must not report success")
	}
	originalInit, originalAuthorization, originalRequest, originalSend := initializeNotificationService, notificationAuthorization, requestNotificationAuthorization, sendNotification
	t.Cleanup(func() {
		initializeNotificationService, notificationAuthorization, requestNotificationAuthorization, sendNotification = originalInit, originalAuthorization, originalRequest, originalSend
	})
	initialized, sent := 0, 0
	initializeNotificationService = func(context.Context) error { initialized++; return nil }
	notificationAuthorization = func(context.Context) (bool, error) { return true, nil }
	sendNotification = func(context.Context, runtime.NotificationOptions) error {
		if initialized != 1 {
			t.Fatal("Initialize before sending")
		}
		sent++
		return nil
	}
	app := &App{ctx: context.Background()}
	if err := app.Notify("Test", "Message"); err != nil {
		t.Fatal(err)
	}
	if err := app.Notify("Test", "Message"); err != nil {
		t.Fatal(err)
	}
	if initialized != 1 || sent != 2 {
		t.Fatal("Initialize once and send each notification")
	}
	sendNotification = func(context.Context, runtime.NotificationOptions) error { return fmt.Errorf("Native failure") }
	if err := app.Notify("Test", "Message"); err == nil {
		t.Fatal("Native send failures must reach the caller")
	}
	notificationAuthorization = func(context.Context) (bool, error) { return false, nil }
	requestNotificationAuthorization = func(context.Context) (bool, error) { return false, nil }
	if err := app.Notify("Test", "Message"); err == nil {
		t.Fatal("Denied permission must not report success")
	}
}
