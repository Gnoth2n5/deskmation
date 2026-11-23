package main

import (
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var initializeNotificationService = runtime.InitializeNotifications
var notificationAuthorization = runtime.CheckNotificationAuthorization
var requestNotificationAuthorization = runtime.RequestNotificationAuthorization
var sendNotification = runtime.SendNotification

func (a *App) initializeNotifications() error {
	a.notificationMu.Lock()
	defer a.notificationMu.Unlock()
	if a.ctx == nil {
		return fmt.Errorf("Notifications require the desktop app. Open Deskmation and try again.")
	}
	if a.notificationsReady {
		return nil
	}
	if err := initializeNotificationService(a.ctx); err != nil {
		return fmt.Errorf("Notifications could not be initialized. Check the system notification service and try again: %w", err)
	}
	a.notificationsReady = true
	return nil
}
