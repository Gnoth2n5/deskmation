# Deskmation final verification results

Date: 2026-11-07.
Status: M5 PASS. Independent review and challenge APPROVE. Integrity audit CLEAN and M5 APPROVE.
The accepted scope covers Phase 0 through Phase 4 and M5 in [PROJECT.md](PROJECT.md).

## Verified results

| Check | Result | Evidence |
| --- | --- | --- |
| Frontend unit tests | 150 passed | `/tmp/deskmation-m5-unit.log` |
| Historical Tiers 1 through 4 | 285 passed | `/tmp/deskmation-m5-contract.log` |
| Tier 5 production helper tests | 18 passed | `/tmp/deskmation-m5-tier5.log` |
| Production Chromium matrix | 34 passed, no page errors | [Browser report](.agents/teamwork/challenger_m5/challenge_report.md) |
| Separate Button DOM fixture | 1 passed on a development server | [Per-case results](.agents/teamwork/challenger_m5/browser_results.json) |
| Real Go backend cases | 40 passed | [Worker report](.agents/teamwork/worker_m5/handoff.md) |
| Frontend production build | Passed | `/tmp/deskmation-m5-build.log` |
| Unmodified Windows release build | Passed | `/tmp/deskmation-m5-wails.log` |
| Instrumented native Windows initial and restart checks | Passed | `/tmp/deskmation-m5-native.log` |

The production browser and native verification used `/assets/index-DC4U8pIO.js`.
The browser checked all accepted feature groups. Its Wails backend was mocked.
The Go and native checks used real App, SQLite, vault, and execution with owned test data.
The native restart check retained workflows and decrypted the test credential before cleanup.
Owned native processes and the debugging listener were stopped.

## Reproduced issues closed

- Click creation now uses the current viewport and measured node rectangles.
- Large numeric ID suffixes use exact arithmetic.
- Dense placement searches beyond the old fixed limit and handles unusable coordinates safely.
- Deletion clears selected Details and pending source connections.
- Catalog dismissal cancels pending creation.
- Input-handle drags do not start output creation.
- Unknown drops are rejected while the catalog is empty.

The regression scripts retain real pointer and keyboard interactions.
Special-key payload checks read serialized JSON because browser automation object transport can omit those keys.
Assertions were not weakened to bypass product failures.

## Release artifact

The unmodified executable is `/tmp/deskmation-m5-build/deskmation.exe`.
Its SHA-256 is `dd127700577795386ba0be1ee950ae8d547b8350b38358b30e4244cac07dc8d1`.
The native verification executable has a separate hash and test-only launch options.
Build manifests, native profile evidence, and reusable commands are in the [worker handoff](.agents/teamwork/worker_m5/handoff.md).

## Interpretation and limits

The 285 historical cases include simulated fixtures and constant assertions. They are not an E2E coverage metric.
The accepted matrix has separate helper, callback, browser, backend, and native evidence. See [TEST_INFRA.md](TEST_INFRA.md).
No code coverage percentage is claimed.

The native verification build skips background trigger startup and uses isolated profile, lock, and debugging options.
The exact unmodified release executable was built and hashed. Its default-profile GUI was not launched.
Premature concurrent database probes returned `SQLITE_BUSY`. Completed UI flows passed. Broad concurrency stress was not performed.
External services, autostart changes, full lifecycle tests, physical devices, and OS-specific scrollbars were not verified.
Linux native UI could not run because GTK and WebKit development packages are absent.
Legacy formatting differences and the lack of effective Deskmation lint remain disclosed.
Full monorepo lint, typechecks, and suites remain for CI.

Read the [final gate record](.agents/teamwork/orchestrator/GATE_STATUS.md) and [handoff](.agents/teamwork/handoff.md) for completion status.
