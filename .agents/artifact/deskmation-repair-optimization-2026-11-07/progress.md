# Planning progress

## November 7, 2026

- Read the planning, ponytail, UI design, and content design skills.
- Read the earlier planning files. Keep them unchanged.
- Confirmed English as the first global product language.
- Created a separate artifact directory for this audit and plan.
- Started the source review. No product code has changed.
- Confirmed that connection serialization has already been repaired.
- Found Switch form coverage, icon lookup, execution order, and input capture gaps.
- The web search endpoint returned HTTP 404. Continue with local source and direct documentation access.
- Direct official documentation access returned HTTP 403. Use the checked-out n8n source as the comparison baseline.
- Found missing credential forms and hidden backend options in IF, Filter, and HTML Extract.
- Checked trigger registration, native notifications, the n8n canvas, and the node details view.
- Completed the 28-row node audit and the implementation stages.
- Added Switch version migration rules and concrete execution/editor acceptance checks.
- Registry coverage and test-file counts passed the first document check. The whitespace check found two Markdown line-break spaces. Removed them before repeating verification.
- Normalized the final newline. Updated the checker to accept no-index's new-file difference status when no check errors are present.
- Final checks passed: 28 registered types have one audit row each, 25 node packages have existing node tests, 94 local links resolve, and all three documents pass Markdown structure and whitespace checks.
- All planning phases are complete. Future implementation stages remain unchecked.
- No application code changed. No build, unit suite, native desktop test, or performance benchmark ran. The plan assigns these checks to the relevant implementation stages and CI.

## Implementation started: November 7, 2026

- The user authorized implementation of the plan.
- Working tree was clean. Current branch is v2 at 0fa593a6.
- Read the plan and current engine, models, trigger manager, callers, and tests.
- Frontend dependencies are installed. The host Go is 1.23.12; the module requires Go 1.26.0. Check the module toolchain before backend tests.
- The cached Go 1.26 toolchain works. Regression tests first reproduced join order, disabled forwarding, cycles, same-file copy, stable descending sort, fractional hours, native notification errors, and Code binary identity.
- Implemented indexed DAG execution, explicit trigger targeting, input snapshots, node-only execution, ancestor preparation, manual pins, and per-node events. Core, Code, IF, Filter, and trigger tests passed after these changes.
- Added credential schemas, collection property metadata, form defaults/visibility/validation, and regression tests for the form helpers.
- Repaired file copying, sorting, date durations/timezones, native notification errors, binary forwarding, and spreadsheet write checks.
- Started global English metadata and a generated registry catalog. Added a large node editor, paged data panes, square nodes, branch add controls, and typed desktop API declarations.
- Integration work remains: locale lookup, stale data tracking, test listeners, HTTP pagination/upload handling, SMTP cancellation, node feature additions, generated bindings, and full focused verification.
- Frontend build passed. The shared connection helper now imports UserError directly to avoid loading unrelated parsers into the desktop bundle.
- English UI lookup and generated node/credential catalogs are connected. Credential, form, and placement tests ran; placement expectations were updated for the new geometry.
- HTTP per-item pagination and SMTP cancellation tests passed. Webhook test listening and listener cleanup tests passed.
- Added typed conditions, dynamic Switch outputs, explicit connection migration/reordering guards, nested typed Set Fields, Item Lists field retention/sort keys/typed duplicate keys/summary, SQL parameters/CRUD/transactions, and File System per-item mode.
- SQL and typed condition/Switch/Set Fields tests passed. Added context-aware atomic file writing and binary Compression input/output.
- Backend execution reuse now keeps server-side input snapshots so step tests do not round-trip large integer data through the renderer.

## November 9, 2026

- Resumed from commit `95f14abe`. The working tree was clean.
- Existing code implements much of Stages 0 through 4. The stage table was stale.
- Started Go and frontend checks. Go cannot compile the three messaging packages because the previous HTTP refactor left unused imports.
- Found an undefined `listen` variable in the whole-workflow handler and an unused output empty-state prop in DataPane.
- Remaining work includes messaging features, catalog coverage, editor result validity, trigger controls, and service/browser checks.
- Regression tests reproduced the whole-workflow `listen` error and incorrect output guidance. Fixed both.
- Added Telegram document/photo uploads and reply/keyboard JSON, Discord embeds/files/mentions, Slack blocks, and opt-in rate-limit retries. Loopback tests cover the new payloads.
- Regression tests reproduced stale upstream reuse and old results being labeled as refreshed. Added server-side input signatures and kept cached data separate from new step results.
- Added email reply-to, multiple binary attachments, text/HTML alternatives, and explicit TLS modes. MIME and service checks remain in progress.
- Docker is available. PostgreSQL 16 and MySQL 8.4 images are cached.
- Web tool returned HTTP 404 again. Direct requests downloaded the official Telegram and Slack reference pages.

### Completed source work

- Completed English copy and descriptor coverage. Removed two remaining Vietnamese credential labels. The coverage test checks accented letters and every static lookup key.
- Rebuilt all node and credential catalogs. Added a read-only `--check` mode. Kept UI credential keys while replacing generated descriptor keys.
- Added missing SupportedCredentials declarations for PostgreSQL, MySQL, Telegram, Discord, Slack, and Email Send. A catalog regression test checks the handler and form contract.
- Fixed credential clearing. It now removes the selected reference. It keeps the node valid.
- Added dialog focus and Escape handling. Nested credential dialogs retain focus and close without closing the node editor. Splitters expose their values.
- Included the name, toolbar, and port rail in node bounds. Paged previews show 50 rows. Edge animation follows the running source node.
- Added workflow input/output signatures, validated source references, and isolated cached output. Run previous nodes reuses valid upstream data. Step requests keep cached input in Go.
- Added waiting countdowns, structured error details, and per-node item counts.
- Added schedule timezone, daily/weekly rules, and next execution data. Invalid schedules cannot block reload.
- Added recursive file watching, depth, and ignore patterns. Added webhook authentication, methods, raw body, and custom response controls.
- Added messaging files/embeds/blocks/replies, email alternatives/attachments/reply-to/TLS, and MySQL TLS modes. Rate-limit retries require an explicit setting.
- Fixed binary HMAC expression handling, timezone rounding, and offset-free custom date parsing.
- Command failures retain stdout and stderr. Cancellation stops child processes on Linux and Windows.
- Marked generated binary files as temporary. Updated the English development guide.
- Regenerated Wails bindings from Go. Kept generated runtime file permissions.

### Verification

- Passed `go -C deskmation test ./... -count=1` with disposable database service variables.
- Passed saved-credential PostgreSQL/MySQL node checks and transaction rollback checks.
- Passed SMTP cancellation and MIME tests with two attachments and text/HTML alternatives.
- Passed all 160 frontend tests with one worker.
- Passed the Deskmation frontend build. Vite reports a main bundle above 500 kB. No bundle split was added without measurements.
- Passed Go vet, catalog `--check`, source formatting, and whitespace checks.
- Passed Chromium checks with the mock Wails bridge. The checks use real rendering and input. They are not native bridge tests.
- Passed the Windows Wails build and isolated real window startup. Passed native Windows command, cancellation, file, webhook, and watcher tests.
- Recorded hardware and action measurements in performance.json and baseline-performance.json. These are single development samples. They include Playwright input and frame waits. No regression limit or speed improvement claim follows from them.

### Checks still open

- Native notification delivery and sound on Windows, macOS, and Linux.
- Native file dialog interaction on all three platforms.
- Real Wails runtime tests on macOS and Linux. This host has no macOS runtime. Linux lacks GTK/WebKit development packages.
- Other Windows shell modes, including PowerShell and Bash. The native command check uses the default Windows shell.
- Full n8n lint, typecheck, and repository suites remain with CI. Deskmation has no configured ESLint policy. Go vet and the package build provide the available static checks.
- Temporary file expiry remains separate work. The current ownership policy does not delete source files.

### Recovery notes

- The workspace created commit `2b3c66fe` during implementation. Preserved it and the staged changes.
- The official WebView loader ignores environment debugger overrides. Used native window automation and native Go tests instead of adding a product debugger path.
- PowerShell required the authored test script to run from a local test file. The test did not change execution policy.
- The first native cleanup found a WebView lock. Closed only processes under the test-owned directory and removed that directory.
- Earlier credential editor screenshots show the missing catalog declaration. The final screenshots are editor-1280.png and editor-1024.png.

- Final results and measurements: [verification.md](verification.md). The final binary is `deskmation/build/bin/deskmation-check.exe`.
- Removed the disposable database containers and baseline worktree. Stopped both test Vite servers. Preserved source commits and staged changes.
