# Findings

- The user asks for a dedicated global database connection page inspired by the supplied DBeaver screenshots.
- The desktop app supports PostgreSQL, MySQL, and SQLite.
- PostgreSQL and MySQL already use shared credential IDs. The credential vault encrypts their data.
- SQLite currently uses an inline path and has no shared credential type.
- Database connection testing is not exposed by the app API.
- Dashboard navigation has workflows, executions, credentials, and settings.
- New nodes should select one saved connection. Existing inline and mixed configurations must keep their behavior until the user converts them.
- Keep basic connection fields and SSL. Omit driver installation, SSH, proxy, and local client settings because the runtime does not support them.
