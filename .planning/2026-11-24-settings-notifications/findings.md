# Findings

- App.Notify sends through Wails but the app never initializes Wails notifications.
- App.Notify returns success when its runtime context is missing.
- Settings silently skips the call when the native bridge is missing.
- Settings records send failures only in the console.
- The Desktop Notification node uses a separate beeep path.
- Data tables store small typed workflow data in the app database. They are optional and distinct from external database connections.
- Keep existing table storage and workflow references. Collapse only the Settings editor and add an explanation.
