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
