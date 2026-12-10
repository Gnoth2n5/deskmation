# Shared database connections

The app has a Database connections page in the dashboard and a shortcut in Settings. It supports PostgreSQL, MySQL, and SQLite.

The connection flow has two screens. Select the database, then enter a connection name and the basic settings. Use Test connection without saving first. Test, Cancel, and Save stay in a fixed footer. Existing connections open directly for editing. Their IDs and database types remain stable.

The existing credential vault stores connection data. Existing PostgreSQL and MySQL credentials remain reusable. New database nodes select a shared connection. Old inline and mixed node settings remain active until the user converts them. Save as database connection uses the current SQL connection builder. Successful conversion removes inline fields from the node and keeps an encrypted shared record. Connections with workflow expressions require fixed values before conversion.

Connection tests have a five-second limit. PostgreSQL and MySQL tests only establish a connection. SQLite tests read the schema in read-only mode. They do not create missing files. Driver installation, SSH, proxy, and local client settings are omitted.

## Verification

- Backend tests cover shared SQLite connections across two workflows, read-only file checks, conversion priority, safe error messages, and connection deadlines.
- Frontend tests cover creation, direct editing, testing without saving, failed tests, and selecting a shared connection.
- Chromium checks cover all three connection types, node selection, conversion, stable IDs, failure feedback, and narrow layouts.
- Wails bindings are generated for TestDatabaseConnection and GetNodeDatabaseConnection.
- All Go tests passed. The focused frontend suite passed 64 tests in six files with one worker.
- TypeScript and Vite builds passed. Focused source lint, formatting, generated catalog checks, and whitespace checks passed.

The browser uses fake native methods. Live PostgreSQL and MySQL servers and the native Wails window are not covered by these UI checks.
